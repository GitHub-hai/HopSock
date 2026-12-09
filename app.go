package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"hopsock/internal/config"
	"hopsock/internal/proxy"
	"hopsock/internal/sshchain"
)

// ConnState 表示隧道运行状态。
type ConnState string

const (
	StateDisconnected ConnState = "disconnected"
	StateConnecting   ConnState = "connecting"
	StateConnected    ConnState = "connected"
	StateError        ConnState = "error"
)

// LogEntry 表示单条精简运行日志。
type LogEntry struct {
	Time    string `json:"time"`
	Level   string `json:"level"`
	Message string `json:"message"`
}

// StatusSnapshot 汇总当前运行状态、监听端点、错误信息和日志。
type StatusSnapshot struct {
	State      ConnState  `json:"state"`
	HopCount   int        `json:"hopCount"`
	ListenAddr string     `json:"listenAddr"`
	Protocol   string     `json:"protocol"`
	Summary    string     `json:"summary"`
	LastError  string     `json:"lastError"`
	ConfigPath string     `json:"configPath"`
	Logs       []LogEntry `json:"logs"`
}

// App 负责绑定前端调用并协调 config / sshchain / proxy 生命周期。
type App struct {
	ctx        context.Context
	mu         sync.Mutex
	cfg        config.AppConfig
	configPath string

	state        ConnState
	hopCount     int
	listenAddr   string
	protocol     string
	summary      string
	lastError    string
	logs         []LogEntry
	chain        *sshchain.Chain
	proxySrv     *proxy.Server
	cancelDial   context.CancelFunc
	sessionToken uint64
}

// NewApp 创建 HopSock 应用实例。
func NewApp() *App {
	return &App{
		cfg:     config.DefaultConfig(),
		state:   StateDisconnected,
		summary: "就绪，配置跳板后点击启动代理隧道",
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	cfg, path, err := config.Load()

	a.mu.Lock()
	a.cfg = cfg
	a.configPath = path
	a.mu.Unlock()

	if err != nil {
		a.appendLog("warn", "加载配置异常，已回退默认配置: "+err.Error())
	} else {
		a.appendLog("info", "已加载配置文件: "+path)
	}
	a.emitStatus()
}

func (a *App) shutdown(ctx context.Context) {
	a.Disconnect()
}

// GetConfig 返回当前持久化的配置。
func (a *App) GetConfig() config.AppConfig {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cfg
}

// SaveConfig 规范化并保存配置到可执行文件同目录的 hopsock.json。
func (a *App) SaveConfig(cfg config.AppConfig) error {
	cfg.Normalize()
	if err := config.Save(cfg); err != nil {
		a.appendLog("error", "保存配置失败: "+err.Error())
		return err
	}
	a.mu.Lock()
	a.cfg = cfg
	a.mu.Unlock()
	return nil
}

// GetStatus 返回当前状态快照与日志列表。
func (a *App) GetStatus() StatusSnapshot {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.snapshotLocked()
}

// ClearLogs 清空日志缓冲并通知前端刷新。
func (a *App) ClearLogs() StatusSnapshot {
	a.mu.Lock()
	a.logs = nil
	snap := a.snapshotLocked()
	a.mu.Unlock()

	a.emitStatus()
	return snap
}

// SelectPrivateKeyFile 弹出系统原生文件选择对话框选择私钥文件。
func (a *App) SelectPrivateKeyFile() (string, error) {
	if a.ctx == nil {
		return "", errors.New("应用上下文未就绪")
	}
	defaultDir := ""
	if home, err := os.UserHomeDir(); err == nil {
		sshDir := filepath.Join(home, ".ssh")
		if info, statErr := os.Stat(sshDir); statErr == nil && info.IsDir() {
			defaultDir = sshDir
		} else {
			defaultDir = home
		}
	}

	selected, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            "选择 SSH 私钥文件",
		DefaultDirectory: defaultDir,
	})
	if err != nil {
		return "", err
	}
	return selected, nil
}

// Connect 保存配置、按顺序建立多级 SSH 链式隧道并启动本地代理监听。
func (a *App) Connect(cfg config.AppConfig) (StatusSnapshot, error) {
	cfg.Normalize()
	if err := config.Save(cfg); err != nil {
		a.appendLog("warn", "自动保存配置失败: "+err.Error())
	}

	if err := cfg.ValidateForConnect(); err != nil {
		a.mu.Lock()
		a.cfg = cfg
		a.state = StateError
		a.lastError = err.Error()
		a.summary = err.Error()
		snap := a.snapshotLocked()
		a.mu.Unlock()

		a.appendLog("error", err.Error())
		a.emitStatus()
		return snap, err
	}

	// 清理可能存在的旧连接
	a.teardownActive()

	dialCtx, cancelDial := context.WithCancel(context.Background())

	a.mu.Lock()
	a.sessionToken++
	token := a.sessionToken
	a.cfg = cfg
	a.cancelDial = cancelDial
	a.state = StateConnecting
	a.hopCount = len(cfg.Hops)
	a.listenAddr = net.JoinHostPort(cfg.ListenAddr, strconv.Itoa(cfg.ListenPort))
	a.protocol = string(cfg.Protocol)
	a.lastError = ""
	a.summary = fmt.Sprintf("正在建立 %d 级 SSH 跳板链路...", len(cfg.Hops))
	a.mu.Unlock()

	a.appendLog("info", fmt.Sprintf("开始建立 %d 跳隧道，目标本地代理 %s (%s)", len(cfg.Hops), a.listenAddr, cfg.Protocol))
	a.emitStatus()

	chain, err := sshchain.Connect(dialCtx, cfg.Hops, sshchain.Options{
		DialTimeout:       10 * time.Second,
		KeepAliveInterval: 15 * time.Second,
		KeepAliveTimeout:  10 * time.Second,
		KeepAliveMaxMiss:  3,
		OnLog: func(level, msg string) {
			a.appendLog(level, msg)
		},
		OnDisconnect: func(hopIdx int, discErr error) {
			a.handleUnexpectedDisconnect(token, hopIdx, discErr)
		},
	})
	cancelDial()

	if err != nil {
		// 若用户已主动取消，则保持 Disconnect 的状态
		a.mu.Lock()
		if a.sessionToken != token || a.state == StateDisconnected {
			snap := a.snapshotLocked()
			a.mu.Unlock()
			return snap, errors.New("连接已取消")
		}
		a.cancelDial = nil
		a.state = StateError
		a.hopCount = 0
		a.lastError = err.Error()
		a.summary = err.Error()
		snap := a.snapshotLocked()
		a.mu.Unlock()

		a.appendLog("error", err.Error())
		a.emitStatus()
		return snap, err
	}

	// 再次检查拨号期间是否被用户取消
	a.mu.Lock()
	if a.sessionToken != token {
		a.mu.Unlock()
		chain.Close()
		return a.GetStatus(), errors.New("连接已取消")
	}
	a.mu.Unlock()

	srv, err := proxy.Start(cfg.ListenAddr, cfg.ListenPort, cfg.Protocol, chain.DialContext, func(level, msg string) {
		a.appendLog(level, msg)
	})
	if err != nil {
		chain.Close()
		a.mu.Lock()
		a.cancelDial = nil
		a.state = StateError
		a.hopCount = 0
		a.lastError = err.Error()
		a.summary = err.Error()
		snap := a.snapshotLocked()
		a.mu.Unlock()

		a.appendLog("error", err.Error())
		a.emitStatus()
		return snap, err
	}

	a.mu.Lock()
	if a.sessionToken != token {
		a.mu.Unlock()
		srv.Close()
		chain.Close()
		return a.GetStatus(), nil
	}
	a.cancelDial = nil
	a.chain = chain
	a.proxySrv = srv
	a.state = StateConnected
	a.hopCount = chain.HopCount()
	a.listenAddr = srv.Addr()
	a.protocol = string(cfg.Protocol)
	a.lastError = ""
	a.summary = fmt.Sprintf("代理运行中 · %d 跳隧道 · %s", a.hopCount, a.listenAddr)
	snap := a.snapshotLocked()
	a.mu.Unlock()

	a.appendLog("success", fmt.Sprintf("本地代理已就绪: %s [%s]，共 %d 跳", a.listenAddr, cfg.Protocol, a.hopCount))
	a.emitStatus()
	return snap, nil
}

// Disconnect 主动断开或取消当前连接，逆序清理代理与 SSH 隧道。
func (a *App) Disconnect() StatusSnapshot {
	a.mu.Lock()
	a.sessionToken++
	wasActive := a.state == StateConnected || a.state == StateConnecting
	a.mu.Unlock()

	a.teardownActive()

	a.mu.Lock()
	a.state = StateDisconnected
	a.hopCount = 0
	a.lastError = ""
	a.summary = "已断开连接"
	snap := a.snapshotLocked()
	a.mu.Unlock()

	if wasActive {
		a.appendLog("info", "已安全断开本地代理与所有 SSH 跳板连接")
	}
	a.emitStatus()
	return snap
}

func (a *App) teardownActive() {
	a.mu.Lock()
	cancel := a.cancelDial
	srv := a.proxySrv
	chain := a.chain
	a.cancelDial = nil
	a.proxySrv = nil
	a.chain = nil
	a.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if srv != nil {
		srv.Close()
	}
	if chain != nil {
		chain.Close()
	}
}

func (a *App) handleUnexpectedDisconnect(token uint64, hopIdx int, err error) {
	a.mu.Lock()
	if a.sessionToken != token || a.state == StateDisconnected {
		a.mu.Unlock()
		return
	}
	srv := a.proxySrv
	chain := a.chain
	a.proxySrv = nil
	a.chain = nil
	a.state = StateError
	a.hopCount = 0
	msg := fmt.Sprintf("第 #%d 跳异常断开: %v", hopIdx, err)
	a.lastError = msg
	a.summary = msg
	a.mu.Unlock()

	if srv != nil {
		srv.Close()
	}
	if chain != nil {
		chain.Close()
	}

	a.appendLog("error", msg)
	a.emitStatus()
}

func (a *App) appendLog(level, msg string) {
	entry := LogEntry{
		Time:    time.Now().Format("15:04:05"),
		Level:   level,
		Message: msg,
	}

	a.mu.Lock()
	a.logs = append(a.logs, entry)
	if len(a.logs) > 100 {
		a.logs = append([]LogEntry(nil), a.logs[len(a.logs)-100:]...)
	}
	a.mu.Unlock()

	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "log:entry", entry)
	}
}

func (a *App) emitStatus() {
	if a.ctx == nil {
		return
	}
	a.mu.Lock()
	snap := a.snapshotLocked()
	a.mu.Unlock()
	runtime.EventsEmit(a.ctx, "status:changed", snap)
}

func (a *App) snapshotLocked() StatusSnapshot {
	logsCopy := make([]LogEntry, len(a.logs))
	copy(logsCopy, a.logs)
	return StatusSnapshot{
		State:      a.state,
		HopCount:   a.hopCount,
		ListenAddr: a.listenAddr,
		Protocol:   a.protocol,
		Summary:    a.summary,
		LastError:  a.lastError,
		ConfigPath: a.configPath,
		Logs:       logsCopy,
	}
}
