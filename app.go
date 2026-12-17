package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/energye/systray"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/crypto/ssh"

	"hopsock/internal/config"
	"hopsock/internal/proxy"
	"hopsock/internal/sshchain"
)

// ConnState 表示单条隧道的运行状态。
type ConnState string

const (
	StateDisconnected ConnState = "disconnected"
	StateConnecting   ConnState = "connecting"
	StateConnected    ConnState = "connected"
	StateError        ConnState = "error"
)

// LogEntry 表示单条精简运行日志。
type LogEntry struct {
	Time     string `json:"time"`
	Level    string `json:"level"`
	Message  string `json:"message"`
	TunnelID string `json:"tunnelId,omitempty"`
}

// TunnelStatus 汇总单条隧道的实时状态、监听端点、错误信息和日志。
type TunnelStatus struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	State      ConnState         `json:"state"`
	Running    bool              `json:"running"`
	IsDropped  bool              `json:"isDropped"`
	HopCount   int               `json:"hopCount"`
	ListenAddr string            `json:"listenAddr"`
	ListenPort int               `json:"listenPort"`
	Protocol   string            `json:"protocol"`
	Summary    string            `json:"summary"`
	LastError       string               `json:"lastError"`
	LatencyMs       int64                `json:"latencyMs"`
	BindReport      *proxy.BindReport    `json:"bindReport,omitempty"`
	HostKeyMismatch *HostKeyMismatchInfo `json:"hostKeyMismatch,omitempty"`
	Logs            []LogEntry           `json:"logs"`
}

// GlobalStatus 汇总所有隧道状态与运行计数。
type GlobalStatus struct {
	RunningCount int                     `json:"runningCount"`
	ConfigPath   string                  `json:"configPath"`
	Tunnels      map[string]TunnelStatus `json:"tunnels"`
	GlobalLogs   []LogEntry              `json:"globalLogs"`
}

// ProbeResult 描述单次链式 SSH 拨测结果。
type ProbeResult struct {
	Success         bool                 `json:"success"`
	LatencyMs       int64                `json:"latency_ms"`
	ErrorMsg        string               `json:"error_msg"`
	HostKeyMismatch *HostKeyMismatchInfo `json:"host_key_mismatch,omitempty"`
}

// HostKeyMismatchInfo 描述可供前端弹窗确认的 SSH 主机指纹冲突只读摘要。
type HostKeyMismatchInfo struct {
	Token                string   `json:"token"`
	HopIndex             int      `json:"hop_index"`
	Host                 string   `json:"host"`
	NormalizedHost       string   `json:"normalized_host"`
	KeyType              string   `json:"key_type"`
	GotFingerprint       string   `json:"got_fingerprint"`
	ExistingFingerprints []string `json:"existing_fingerprints"`
	TunnelID             string   `json:"tunnel_id,omitempty"`
	TunnelName           string   `json:"tunnel_name,omitempty"`
}

type pendingHostKey struct {
	host           string
	normalizedHost string
	keyType        string
	fingerprint    string
	key            ssh.PublicKey
	knownHostsPath string
	tunnelID       string
	expiresAt      time.Time
}

// ImportAllPreview 描述全局配置导入前的预览摘要信息。
type ImportAllPreview struct {
	Filename       string `json:"filename"`
	TunnelCount    int    `json:"tunnel_count"`
	SavedHostCount int    `json:"saved_host_count"`
	ExportedAt     string `json:"exported_at,omitempty"`
}

// TunnelInstance 维护单条隧道独立隔离的运行时资源与状态。
type TunnelInstance struct {
	mu           sync.Mutex
	id           string
	name         string
	state        ConnState
	isDropped    bool
	hopCount     int
	listenAddr   string
	listenPort   int
	protocol     string
	summary      string
	lastError       string
	latencyMs       int64
	bindReport      *proxy.BindReport
	hostKeyMismatch *HostKeyMismatchInfo
	logs            []LogEntry
	chain        *sshchain.Chain
	listeners    []net.Listener
	proxySrv     *proxy.Server
	cancelDial   context.CancelFunc
	sessionToken uint64
}

func newTunnelInstance(t config.TunnelConfig) *TunnelInstance {
	return &TunnelInstance{
		id:         t.ID,
		name:       t.Name,
		state:      StateDisconnected,
		listenPort: t.ListenPort,
		protocol:   string(t.Protocol),
		latencyMs:  -1,
		summary:    "Ready. Configure hops and start a tunnel.",
	}
}

func (inst *TunnelInstance) snapshotLocked() TunnelStatus {
	logsCopy := make([]LogEntry, len(inst.logs))
	copy(logsCopy, inst.logs)
	var reportCopy *proxy.BindReport
	if inst.bindReport != nil {
		r := *inst.bindReport
		r.Succeeded = append([]string(nil), inst.bindReport.Succeeded...)
		r.Failed = append([]proxy.BindError(nil), inst.bindReport.Failed...)
		reportCopy = &r
	}
	var mismatchCopy *HostKeyMismatchInfo
	if inst.hostKeyMismatch != nil {
		m := *inst.hostKeyMismatch
		m.ExistingFingerprints = append([]string(nil), inst.hostKeyMismatch.ExistingFingerprints...)
		mismatchCopy = &m
	}
	running := inst.state == StateConnected
	dropped := inst.isDropped && inst.state == StateError
	return TunnelStatus{
		ID:              inst.id,
		Name:            inst.name,
		State:           inst.state,
		Running:         running,
		IsDropped:       dropped,
		HopCount:        inst.hopCount,
		ListenAddr:      inst.listenAddr,
		ListenPort:      inst.listenPort,
		Protocol:        inst.protocol,
		Summary:         inst.summary,
		LastError:       inst.lastError,
		LatencyMs:       inst.latencyMs,
		BindReport:      reportCopy,
		HostKeyMismatch: mismatchCopy,
		Logs:            logsCopy,
	}
}

// App 负责绑定前端调用并协调多隧道并发实例的生命周期。
type App struct {
	ctx            context.Context
	mu             sync.Mutex
	bindMu         sync.Mutex
	cfg            config.AppConfig
	configPath     string
	instances      map[string]*TunnelInstance
	globalLogs     []LogEntry
	isQuitting     atomic.Bool
	trayStarted    atomic.Bool
	trayStartOnce  sync.Once
	trayEndOnce    sync.Once
	cleanupOnce    sync.Once
	quitOnce       sync.Once
	trayEnd          func()
	trayShowItem     *systray.MenuItem
	trayDiscItem     *systray.MenuItem
	trayQuitItem     *systray.MenuItem
	updating         atomic.Bool
	windowReady       atomic.Bool
	windowHidden      atomic.Bool
	trimSeq           atomic.Uint64
	isMaximized       atomic.Bool
	latestReleaseURL  string
	latestDownloadURL string
	latestChecksumURL string
	latestAssetName   string
	releaseLock       func()
	releaseLockOnce   sync.Once
	pendingImport     *config.GlobalExportFile
	pendingImportFile string
	pendingHostKeys   map[string]pendingHostKey
}

// SetInstanceLockRelease 注册单实例锁释放回调，供自更新重启新进程前提前释放互斥锁。
func (a *App) SetInstanceLockRelease(fn func()) {
	a.mu.Lock()
	a.releaseLock = fn
	a.mu.Unlock()
}

func (a *App) releaseInstanceLock() {
	a.releaseLockOnce.Do(func() {
		a.mu.Lock()
		fn := a.releaseLock
		a.mu.Unlock()
		if fn != nil {
			fn()
		}
	})
}

// NewApp 创建 HopSock 应用实例。
func NewApp() *App {
	cfg := config.DefaultConfig()
	instances := make(map[string]*TunnelInstance, len(cfg.Tunnels))
	for _, t := range cfg.Tunnels {
		instances[t.ID] = newTunnelInstance(t)
	}
	return &App{
		cfg:       cfg,
		instances: instances,
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	cleanupOldUpdateFiles()
	cfg, meta, err := config.Load()

	a.mu.Lock()
	a.cfg = cfg
	a.configPath = meta.Path
	a.syncInstancesLocked(cfg)
	a.mu.Unlock()
	a.isMaximized.Store(cfg.WindowMaximized)

	if err != nil {
		a.appendGlobalLog("warn", "Failed to load config, falling back to defaults: "+err.Error())
	} else {
		if meta.MigratedLegacy {
			a.appendGlobalLog("success", "Migrated legacy config to "+meta.Path)
		} else {
			a.appendGlobalLog("info", fmt.Sprintf("HopSock %s started, loaded config: %s", Version, meta.Path))
		}
		if meta.EncryptedUpgraded {
			a.appendGlobalLog("success", "Upgraded stored credentials to encrypted format (enc:v1)")
		}
	}

	for _, w := range meta.Warnings {
		a.appendGlobalLog("warn", w.Message)
		a.mu.Lock()
		inst := a.instances[w.TunnelID]
		a.mu.Unlock()
		if inst != nil {
			inst.mu.Lock()
			inst.summary = w.Message
			inst.mu.Unlock()
			a.appendTunnelLog(inst, "warn", w.Message)
		}
	}

	a.emitGlobalStatus()
	a.SetWindowTheme(cfg.Theme)
	a.startTray()
}

func (a *App) domReady(ctx context.Context) {
	a.mu.Lock()
	shouldMaximise := a.cfg.WindowMaximized
	savedW := a.cfg.WindowWidth
	savedH := a.cfg.WindowHeight
	a.mu.Unlock()

	maxW, maxH := a.getMaxWindowBounds(ctx)
	clampedW, clampedH := clampNormalWindowSize(savedW, savedH, maxW, maxH)

	a.isMaximized.Store(shouldMaximise)
	if shouldMaximise {
		if clampedW != savedW || clampedH != savedH {
			a.mu.Lock()
			a.cfg.WindowWidth = clampedW
			a.cfg.WindowHeight = clampedH
			a.mu.Unlock()
			a.updateWindowGeometry(0, 0, true, true)
		}
		a.applyMaximizedLayout(ctx)
	} else {
		runtime.WindowSetMinSize(ctx, config.MinWindowWidth, config.MinWindowHeight)
		runtime.WindowSetMaxSize(ctx, maxW, maxH)
		if clampedW != savedW || clampedH != savedH {
			runtime.WindowSetSize(ctx, clampedW, clampedH)
			a.updateWindowGeometry(clampedW, clampedH, false, false)
		}
		runtime.EventsEmit(ctx, "window:maximized", false)
	}
	a.windowReady.Store(true)
}

func (a *App) beforeClose(ctx context.Context) bool {
	return a.handleCloseRequest(ctx, true)
}

// RequestClose 供无边框标题栏关闭按钮调用，按用户配置的 close_action 决定隐藏托盘、直接退出或弹出首次确认框。
func (a *App) RequestClose() {
	_ = a.handleCloseRequest(a.ctx, false)
}

func (a *App) handleCloseRequest(ctx context.Context, fromBeforeClose bool) bool {
	if a.isQuitting.Load() {
		return false
	}

	a.mu.Lock()
	action := config.NormalizeCloseAction(a.cfg.CloseAction)
	a.mu.Unlock()

	switch action {
	case config.CloseActionTray:
		a.HideToTray()
		return true
	case config.CloseActionQuit:
		if fromBeforeClose {
			a.isQuitting.Store(true)
			return false
		}
		go a.QuitApp()
		return true
	default:
		if ctx != nil {
			runtime.WindowShow(ctx)
			runtime.WindowUnminimise(ctx)
			runtime.EventsEmit(ctx, "app:confirm-close")
		}
		return true
	}
}

func (a *App) shutdown(ctx context.Context) {
	a.isQuitting.Store(true)
	a.cleanupBeforeExit()
}

// syncInstancesLocked 确保 instances 映射与当前配置中的隧道列表保持同步（加锁顺序：a.mu -> inst.mu）。
func (a *App) syncInstancesLocked(cfg config.AppConfig) {
	activeIDs := make(map[string]struct{}, len(cfg.Tunnels))
	for _, t := range cfg.Tunnels {
		activeIDs[t.ID] = struct{}{}
		inst, exists := a.instances[t.ID]
		if !exists {
			a.instances[t.ID] = newTunnelInstance(t)
			continue
		}
		inst.mu.Lock()
		inst.name = t.Name
		if inst.state == StateDisconnected || inst.state == StateError {
			inst.listenPort = t.ListenPort
			inst.protocol = string(t.Protocol)
		}
		inst.mu.Unlock()
	}

	// 清理已从配置移除且未在运行的孤立实例
	for id, inst := range a.instances {
		if _, keep := activeIDs[id]; keep {
			continue
		}
		inst.mu.Lock()
		busy := inst.state == StateConnecting || inst.state == StateConnected
		inst.mu.Unlock()
		if !busy {
			delete(a.instances, id)
		}
	}
}

func (a *App) getOrCreateInstance(t config.TunnelConfig) *TunnelInstance {
	a.mu.Lock()
	defer a.mu.Unlock()
	inst, exists := a.instances[t.ID]
	if !exists {
		inst = newTunnelInstance(t)
		a.instances[t.ID] = inst
	}
	return inst
}

// GetVersion 返回构建注入的版本号。
func (a *App) GetVersion() string {
	return Version
}

// GetRepoURL 返回项目 GitHub 仓库地址。
func (a *App) GetRepoURL() string {
	return RepoURL
}

// SetWindowTheme 根据前端主题同步原生窗口标题栏/边框与背景色。
func (a *App) SetWindowTheme(theme string) {
	if a.ctx == nil {
		return
	}
	switch config.NormalizeTheme(theme) {
	case config.ThemeLight:
		runtime.WindowSetLightTheme(a.ctx)
		runtime.WindowSetBackgroundColour(a.ctx, 248, 250, 252, 255)
	case config.ThemeDark:
		runtime.WindowSetDarkTheme(a.ctx)
		runtime.WindowSetBackgroundColour(a.ctx, 9, 13, 22, 255)
	default:
		runtime.WindowSetSystemDefaultTheme(a.ctx)
	}
}

// GetConfig 返回当前持久化的多隧道配置。
func (a *App) GetConfig() config.AppConfig {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cfg
}

// SaveConfig 规范化并保存配置到 ~/.hopsock/hopsock.json（保留实时维护的窗口尺寸与最大化状态）。
func (a *App) SaveConfig(cfg config.AppConfig) error {
	a.mu.Lock()
	cfg.WindowWidth = a.cfg.WindowWidth
	cfg.WindowHeight = a.cfg.WindowHeight
	cfg.WindowMaximized = a.cfg.WindowMaximized
	a.mu.Unlock()

	cfg.Normalize()
	if err := config.Save(cfg); err != nil {
		a.appendGlobalLog("error", "Failed to save config: "+err.Error())
		return err
	}
	a.mu.Lock()
	a.cfg = cfg
	a.syncInstancesLocked(cfg)
	a.mu.Unlock()
	a.updateTrayLanguage(cfg.Language)
	return nil
}

// GetAllStatus 返回全部隧道的实时状态映射与运行计数。
func (a *App) GetAllStatus() GlobalStatus {
	a.mu.Lock()
	cfg := a.cfg
	configPath := a.configPath
	instList := make([]*TunnelInstance, 0, len(a.instances))
	for _, t := range cfg.Tunnels {
		if inst, ok := a.instances[t.ID]; ok {
			instList = append(instList, inst)
		}
	}
	gLogs := make([]LogEntry, len(a.globalLogs))
	copy(gLogs, a.globalLogs)
	a.mu.Unlock()

	tunnels := make(map[string]TunnelStatus, len(instList))
	runningCount := 0
	for _, inst := range instList {
		inst.mu.Lock()
		snap := inst.snapshotLocked()
		inst.mu.Unlock()
		if snap.State == StateConnected {
			runningCount++
		}
		tunnels[snap.ID] = snap
	}

	return GlobalStatus{
		RunningCount: runningCount,
		ConfigPath:   configPath,
		Tunnels:      tunnels,
		GlobalLogs:   gLogs,
	}
}

// ClearTunnelLogs 清空指定隧道的日志缓冲并通知前端刷新。
func (a *App) ClearTunnelLogs(tunnelID string) TunnelStatus {
	a.mu.Lock()
	inst := a.instances[tunnelID]
	a.mu.Unlock()
	if inst == nil {
		return TunnelStatus{ID: tunnelID, State: StateDisconnected, LatencyMs: -1}
	}

	inst.mu.Lock()
	inst.logs = nil
	snap := inst.snapshotLocked()
	inst.mu.Unlock()

	a.emitTunnelStatus(snap)
	return snap
}

// SelectPrivateKeyFile 弹出系统原生文件选择对话框选择私钥文件。
func (a *App) SelectPrivateKeyFile() (string, error) {
	if a.ctx == nil {
		return "", errors.New("application context is not ready")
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

	title := "选择 SSH 私钥文件"
	if a.currentLanguage() == config.LangEN {
		title = "Select SSH Private Key"
	}
	selected, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            title,
		DefaultDirectory: defaultDir,
	})
	if err != nil {
		return "", err
	}
	return selected, nil
}

// ExportTunnel 将指定隧道脱敏（清空 password/passphrase，剥离内部 ID）后导出为独立 JSON 文件。
func (a *App) ExportTunnel(tunnelID string) error {
	if a.ctx == nil {
		return errors.New("application context is not ready")
	}

	a.mu.Lock()
	target, ok := a.cfg.FindTunnel(tunnelID)
	a.mu.Unlock()
	if !ok {
		return fmt.Errorf("tunnel %q not found", tunnelID)
	}

	payload, err := config.BuildExportPayload(target)
	if err != nil {
		return err
	}

	title := "导出隧道配置（已自动脱敏）"
	if a.currentLanguage() == config.LangEN {
		title = "Export Tunnel Config (Sanitized)"
	}
	defaultName := fmt.Sprintf("hopsock-%d.json", target.ListenPort)
	savePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           title,
		DefaultFilename: defaultName,
		Filters: []runtime.FileFilter{
			{DisplayName: "HopSock Config (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil {
		return err
	}
	if savePath == "" {
		return errors.New("cancelled")
	}

	if err := os.WriteFile(savePath, payload, 0o600); err != nil {
		return fmt.Errorf("failed to write export file: %w", err)
	}
	a.appendGlobalLog("info", fmt.Sprintf("Exported sanitized tunnel config to %s", savePath))
	return nil
}

func readFileWithLimit(path string, maxBytes int64) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open import file: %w", err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("failed to stat import file: %w", err)
	}
	if info.IsDir() {
		return nil, errors.New("import path must be a file")
	}

	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("failed to read import file: %w", err)
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("import file exceeds %dMB limit", maxBytes>>20)
	}
	return data, nil
}

// ImportTunnel 从本地 JSON 文件导入单条隧道配置（二次强制清空密码），追加并激活后自动持久化。
func (a *App) ImportTunnel() (*config.TunnelConfig, error) {
	if a.ctx == nil {
		return nil, errors.New("application context is not ready")
	}

	title := "导入 HopSock 隧道配置"
	if a.currentLanguage() == config.LangEN {
		title = "Import HopSock Tunnel Config"
	}
	openPath, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: title,
		Filters: []runtime.FileFilter{
			{DisplayName: "HopSock Config (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil {
		return nil, err
	}
	if openPath == "" {
		return nil, nil
	}

	data, err := readFileWithLimit(openPath, 1<<20)
	if err != nil {
		return nil, err
	}

	imported, _, err := config.ParseImportPayload(data)
	if err != nil {
		return nil, err
	}

	a.mu.Lock()
	nextCfg := a.cfg.Clone()
	existingIDs := make(map[string]struct{}, len(nextCfg.Tunnels))
	for _, t := range nextCfg.Tunnels {
		existingIDs[t.ID] = struct{}{}
	}
	if _, dup := existingIDs[imported.ID]; dup {
		imported.ID = fmt.Sprintf("tunnel-%d", time.Now().UnixNano()+1)
	}
	nextCfg.Tunnels = append(nextCfg.Tunnels, imported)
	nextCfg.ActiveID = imported.ID
	a.mu.Unlock()

	if err := a.SaveConfig(nextCfg); err != nil {
		return nil, err
	}
	a.emitGlobalStatus()
	a.appendGlobalLog("info", fmt.Sprintf("Imported tunnel config (port %d)", imported.ListenPort))
	return &imported, nil
}

// ExportAllConfig 将全部隧道与已存跳板库严格脱敏（不含本机外观偏好、不含密码）后导出为全局备份 JSON。
func (a *App) ExportAllConfig() error {
	if a.ctx == nil {
		return errors.New("application context is not ready")
	}

	a.mu.Lock()
	cfgSnap := a.cfg.Clone()
	lang := config.NormalizeLanguage(a.cfg.Language)
	activeInst := a.instances[a.cfg.ActiveID]
	a.mu.Unlock()

	payload, err := config.BuildGlobalExportPayload(cfgSnap)
	if err != nil {
		return err
	}

	title := "导出全部配置（已自动脱敏）"
	if lang == config.LangEN {
		title = "Export All Config (Sanitized)"
	}
	defaultName := fmt.Sprintf("hopsock-backup-%s.json", time.Now().Format("20060102"))
	savePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           title,
		DefaultFilename: defaultName,
		Filters: []runtime.FileFilter{
			{DisplayName: "HopSock Backup (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil {
		return err
	}
	if savePath == "" {
		return errors.New("cancelled")
	}

	if err := os.WriteFile(savePath, payload, 0o600); err != nil {
		return fmt.Errorf("failed to write export file: %w", err)
	}

	logMsg := fmt.Sprintf("Exported %d tunnel(s) and %d saved host(s).", len(cfgSnap.Tunnels), len(cfgSnap.SavedHosts))
	a.appendGlobalLog("info", logMsg)
	if activeInst != nil {
		a.appendTunnelLog(activeInst, "info", logMsg)
	}
	a.emitGlobalStatus()
	return nil
}

func (a *App) prepareImportAllBytes(filename string, data []byte) (*ImportAllPreview, error) {
	parsed, err := config.ParseGlobalImportPayload(data)
	if err != nil {
		return nil, err
	}

	a.mu.Lock()
	a.pendingImport = parsed
	a.pendingImportFile = filename
	a.mu.Unlock()

	return &ImportAllPreview{
		Filename:       filename,
		TunnelCount:    len(parsed.Tunnels),
		SavedHostCount: len(parsed.SavedHosts),
		ExportedAt:     parsed.ExportedAt,
	}, nil
}

// PrepareImportAll 选择并校验全局配置备份文件，暂存待导入数据并返回预览摘要供前端确认。
func (a *App) PrepareImportAll() (*ImportAllPreview, error) {
	if a.ctx == nil {
		return nil, errors.New("application context is not ready")
	}

	title := "导入 HopSock 全局配置备份"
	if a.currentLanguage() == config.LangEN {
		title = "Import HopSock Full Backup"
	}
	openPath, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: title,
		Filters: []runtime.FileFilter{
			{DisplayName: "HopSock Backup (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil {
		return nil, err
	}
	if openPath == "" {
		a.CancelImportAll()
		return nil, nil
	}

	data, err := readFileWithLimit(openPath, 10<<20)
	if err != nil {
		return nil, err
	}

	return a.prepareImportAllBytes(filepath.Base(openPath), data)
}

// CancelImportAll 清理暂存的待导入全局配置数据。
func (a *App) CancelImportAll() {
	a.mu.Lock()
	a.pendingImport = nil
	a.pendingImportFile = ""
	a.mu.Unlock()
}

// ConfirmImportAll 按指定模式（"merge" 或 "overwrite"）落盘暂存的全局配置并返回最新配置。
func (a *App) ConfirmImportAll(mode string) (*config.AppConfig, error) {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode != "merge" && mode != "overwrite" {
		return nil, fmt.Errorf("unsupported import mode %q", mode)
	}

	a.mu.Lock()
	staged := a.pendingImport
	a.mu.Unlock()
	if staged == nil {
		return nil, errors.New("no pending global import; please select a backup file first")
	}

	// 覆盖模式必须先安全断开所有运行中的隧道并释放端口
	if mode == "overwrite" {
		a.DisconnectAll()
	}

	a.mu.Lock()
	var nextCfg config.AppConfig
	if mode == "merge" {
		nextCfg = config.MergeGlobalImport(a.cfg, *staged)
	} else {
		nextCfg = config.OverwriteGlobalImport(a.cfg, *staged)
	}
	nextCfg.WindowWidth = a.cfg.WindowWidth
	nextCfg.WindowHeight = a.cfg.WindowHeight
	nextCfg.WindowMaximized = a.cfg.WindowMaximized
	a.mu.Unlock()

	if err := config.Save(nextCfg); err != nil {
		a.appendGlobalLog("error", "Failed to save imported config: "+err.Error())
		return nil, err
	}

	a.mu.Lock()
	a.cfg = nextCfg
	if mode == "overwrite" {
		fresh := make(map[string]*TunnelInstance, len(nextCfg.Tunnels))
		for _, t := range nextCfg.Tunnels {
			fresh[t.ID] = newTunnelInstance(t)
		}
		a.instances = fresh
	} else {
		a.syncInstancesLocked(nextCfg)
	}
	a.pendingImport = nil
	a.pendingImportFile = ""
	activeInst := a.instances[nextCfg.ActiveID]
	resCfg := nextCfg.Clone()
	a.mu.Unlock()

	var logMsg string
	if mode == "merge" {
		logMsg = fmt.Sprintf("Imported all config (merge): +%d tunnel(s), +%d saved host(s). Passwords and key paths cleared for security.", len(staged.Tunnels), len(staged.SavedHosts))
	} else {
		logMsg = fmt.Sprintf("Imported all config (overwrite): %d tunnel(s), %d saved host(s). Passwords and key paths cleared for security.", len(staged.Tunnels), len(staged.SavedHosts))
	}
	a.appendGlobalLog("info", logMsg)
	if activeInst != nil {
		a.appendTunnelLog(activeInst, "info", logMsg)
	}

	a.emitGlobalStatus()
	a.updateTrayLanguage(resCfg.Language)
	return &resCfg, nil
}

// ConnectTunnel 保存配置后启动指定 ID 的隧道实例（互不影响其他运行中的隧道）。
func (a *App) ConnectTunnel(tunnelID string, cfg config.AppConfig) (TunnelStatus, error) {
	cfg.Normalize()
	if err := config.Save(cfg); err != nil {
		a.appendGlobalLog("warn", "Auto-save config failed: "+err.Error())
	}

	a.mu.Lock()
	a.cfg = cfg
	a.syncInstancesLocked(cfg)
	a.mu.Unlock()

	target, ok := cfg.FindTunnel(tunnelID)
	if !ok {
		err := fmt.Errorf("tunnel %q not found", tunnelID)
		return TunnelStatus{ID: tunnelID, State: StateError, LastError: err.Error(), Summary: err.Error(), LatencyMs: -1}, err
	}
	return a.connectSingleTunnel(target)
}

func tunnelDisplayName(target config.TunnelConfig) string {
	name := strings.TrimSpace(target.Name)
	if name != "" {
		return name
	}
	return target.ID
}

func formatValidationLog(displayName string, t config.TunnelConfig) string {
	if t.ListenPort < 1 || t.ListenPort > 65535 {
		return fmt.Sprintf("Tunnel [%s] validation failed: local listen port must be between 1 and 65535", displayName)
	}
	if len(t.Hops) == 0 {
		return fmt.Sprintf("Tunnel [%s] validation failed: at least 1 SSH hop is required", displayName)
	}
	for i, h := range t.Hops {
		idx := i + 1
		if strings.TrimSpace(h.Host) == "" {
			return fmt.Sprintf("Tunnel [%s] validation failed: hop #%d host is required", displayName, idx)
		}
		if h.Port < 1 || h.Port > 65535 {
			return fmt.Sprintf("Tunnel [%s] validation failed: hop #%d SSH port must be between 1 and 65535", displayName, idx)
		}
		if strings.TrimSpace(h.Username) == "" {
			return fmt.Sprintf("Tunnel [%s] validation failed: hop #%d username is required", displayName, idx)
		}
		if h.AuthType == config.AuthKey && strings.TrimSpace(h.KeyPath) == "" {
			return fmt.Sprintf("Tunnel [%s] validation failed: hop #%d private key path is required", displayName, idx)
		}
	}
	return fmt.Sprintf("Tunnel [%s] validation failed", displayName)
}

func (a *App) connectSingleTunnel(target config.TunnelConfig) (TunnelStatus, error) {
	inst := a.getOrCreateInstance(target)
	displayName := tunnelDisplayName(target)

	// 先递增会话令牌使旧会话异步断连回调立即失效，再清理残留连接（绝不触碰其他隧道）
	inst.mu.Lock()
	inst.sessionToken++
	wasDropped := inst.isDropped
	inst.isDropped = false
	inst.mu.Unlock()

	if err := target.ValidateForConnect(); err != nil {
		inst.mu.Lock()
		inst.name = target.Name
		inst.state = StateError
		inst.lastError = err.Error()
		inst.summary = err.Error()
		inst.latencyMs = -1
		inst.bindReport = nil
		inst.mu.Unlock()

		a.appendTunnelLog(inst, "error", formatValidationLog(displayName, target))
		inst.mu.Lock()
		snap := inst.snapshotLocked()
		inst.mu.Unlock()

		a.emitTunnelStatus(snap)
		a.emitGlobalStatus()
		return snap, err
	}

	// 清理该隧道自身可能残留的旧连接（绝不触碰其他隧道）
	a.teardownInstance(inst)

	// 1. 先绑端口（精确分场景绑定：127.0.0.1 单口监听，0.0.0.0 逐网卡绑定）
	a.bindMu.Lock()
	listeners, report := proxy.BindListeners(target.ListenAddr, target.ListenPort)
	a.bindMu.Unlock()

	report.TunnelID = target.ID
	report.TunnelName = displayName

	if report.Status == "failed" {
		summaryErr := proxy.FormatBindSummary(report)
		err := errors.New(summaryErr)

		inst.mu.Lock()
		inst.name = target.Name
		inst.state = StateError
		inst.hopCount = 0
		inst.listenPort = target.ListenPort
		inst.listenAddr = net.JoinHostPort(target.ListenAddr, strconv.Itoa(target.ListenPort))
		inst.protocol = string(target.Protocol)
		inst.lastError = summaryErr
		inst.summary = summaryErr
		inst.latencyMs = -1
		inst.bindReport = &report
		inst.mu.Unlock()

		if target.ListenAddr != "0.0.0.0" {
			f := report.Failed[0]
			a.appendTunnelLog(inst, "error", fmt.Sprintf("[ERROR] Tunnel [%s] failed to start: listen tcp %s failed (%s)", displayName, f.Addr, proxy.EnglishBindReason(f)))
		} else {
			a.appendTunnelLog(inst, "error", fmt.Sprintf("[ERROR] Tunnel [%s] failed to start: failed to bind any interface on 0.0.0.0:%d", displayName, target.ListenPort))
			for _, f := range report.Failed {
				a.appendTunnelLog(inst, "error", fmt.Sprintf("[ERROR]  Failed: %s (%s)", f.Addr, proxy.EnglishBindReason(f)))
			}
		}

		inst.mu.Lock()
		snap := inst.snapshotLocked()
		inst.mu.Unlock()

		a.emitTunnelStatus(snap)
		a.emitGlobalStatus()
		a.emitBindReport(report)
		return snap, err
	}

	dialCtx, cancelDial := context.WithCancel(context.Background())

	// 立即将已绑定的监听器存入实例，确保 SSH 握手期间取消或退出时能同步释放所有端口
	inst.mu.Lock()
	inst.sessionToken++
	token := inst.sessionToken
	inst.name = target.Name
	inst.cancelDial = cancelDial
	inst.listeners = listeners
	inst.bindReport = &report
	inst.state = StateConnecting
	inst.isDropped = false
	inst.hopCount = len(target.Hops)
	inst.listenPort = target.ListenPort
	if len(report.Succeeded) > 0 && (target.ListenAddr != "0.0.0.0" || report.Status == "partial") {
		inst.listenAddr = report.Succeeded[0]
	} else {
		inst.listenAddr = net.JoinHostPort(target.ListenAddr, strconv.Itoa(target.ListenPort))
	}
	inst.protocol = string(target.Protocol)
	inst.lastError = ""
	inst.latencyMs = -1
	inst.hostKeyMismatch = nil
	inst.summary = fmt.Sprintf("Dialing %d-hop SSH chain...", len(target.Hops))
	connectingSnap := inst.snapshotLocked()
	inst.mu.Unlock()

	a.appendTunnelLog(inst, "info", fmt.Sprintf("Tunnel [%s] pre-bound %d address(es), dialing %d-hop SSH chain (%s)", displayName, len(listeners), len(target.Hops), target.Protocol))
	a.emitTunnelStatus(connectingSnap)
	a.emitGlobalStatus()

	// 2. 再连 SSH 跳板链
	chain, err := sshchain.Connect(dialCtx, target.Hops, sshchain.Options{
		DialTimeout:       10 * time.Second,
		KeepAliveInterval: 15 * time.Second,
		KeepAliveTimeout:  10 * time.Second,
		KeepAliveMaxMiss:  3,
		OnLog: func(level, msg string) {
			a.appendTunnelLog(inst, level, msg)
		},
		OnDisconnect: func(hopIdx int, discErr error) {
			a.handleUnexpectedDisconnect(inst, token, hopIdx, discErr)
		},
		OnLatency: func(rttMs int64) {
			a.updateTunnelLatency(inst, token, rttMs)
		},
	})
	cancelDial()

	if err != nil {
		var mismatchInfo *HostKeyMismatchInfo
		var mismatchErr *sshchain.HostKeyMismatchError
		if errors.As(err, &mismatchErr) {
			mismatchInfo = a.registerPendingHostKey(mismatchErr, target.ID, displayName)
		}

		var toClose []net.Listener
		inst.mu.Lock()
		toClose = inst.listeners
		inst.listeners = nil
		inst.cancelDial = nil
		if inst.sessionToken != token || inst.state == StateDisconnected {
			snap := inst.snapshotLocked()
			inst.mu.Unlock()
			proxy.CloseListeners(toClose)
			return snap, errors.New("connection canceled")
		}
		inst.state = StateError
		inst.hopCount = 0
		inst.lastError = err.Error()
		inst.summary = err.Error()
		inst.bindReport = nil
		inst.hostKeyMismatch = mismatchInfo
		snap := inst.snapshotLocked()
		inst.mu.Unlock()

		proxy.CloseListeners(toClose)
		a.appendTunnelLog(inst, "error", err.Error())
		a.emitTunnelStatus(snap)
		a.emitGlobalStatus()
		return snap, err
	}

	// 检查拨号期间是否被主动取消
	inst.mu.Lock()
	if inst.sessionToken != token {
		toClose := inst.listeners
		inst.listeners = nil
		snap := inst.snapshotLocked()
		inst.mu.Unlock()
		proxy.CloseListeners(toClose)
		chain.Close()
		return snap, errors.New("connection canceled")
	}
	activeListeners := inst.listeners
	inst.mu.Unlock()

	// 3. 将所有已绑定监听器接入多协议代理服务
	proxyAuth := proxy.ProxyAuth{
		Username: target.ProxyUser,
		Password: target.ProxyPass,
	}
	if target.ListenAddr == "0.0.0.0" && !proxyAuth.Enabled() {
		a.appendTunnelLog(inst, "warn", fmt.Sprintf("Tunnel [%s] exposed on 0.0.0.0 without proxy authentication", displayName))
	}
	srv, err := proxy.StartWithOptions(activeListeners, target.Protocol, chain.DialContext, func(level, msg string) {
		a.appendTunnelLog(inst, level, msg)
	}, proxy.ServerOptions{Auth: proxyAuth})
	if err != nil {
		proxy.CloseListeners(activeListeners)
		chain.Close()
		inst.mu.Lock()
		inst.listeners = nil
		inst.cancelDial = nil
		inst.state = StateError
		inst.hopCount = 0
		inst.lastError = err.Error()
		inst.summary = err.Error()
		inst.bindReport = nil
		snap := inst.snapshotLocked()
		inst.mu.Unlock()

		a.appendTunnelLog(inst, "error", err.Error())
		a.emitTunnelStatus(snap)
		a.emitGlobalStatus()
		return snap, err
	}

	inst.mu.Lock()
	if inst.sessionToken != token {
		inst.listeners = nil
		snap := inst.snapshotLocked()
		inst.mu.Unlock()
		srv.Close()
		chain.Close()
		return snap, nil
	}
	inst.cancelDial = nil
	inst.chain = chain
	inst.proxySrv = srv
	inst.listeners = activeListeners
	inst.state = StateConnected
	inst.isDropped = false
	inst.hopCount = chain.HopCount()
	if report.Status == "partial" && len(report.Succeeded) > 0 {
		inst.listenAddr = report.Succeeded[0]
	} else if target.ListenAddr == "0.0.0.0" {
		inst.listenAddr = net.JoinHostPort("0.0.0.0", strconv.Itoa(target.ListenPort))
	} else if len(report.Succeeded) > 0 {
		inst.listenAddr = report.Succeeded[0]
	} else {
		inst.listenAddr = srv.Addr()
	}
	inst.listenPort = target.ListenPort
	inst.protocol = string(target.Protocol)
	inst.lastError = ""
	inst.hostKeyMismatch = nil
	if report.Status == "partial" {
		inst.summary = fmt.Sprintf("Partially bound (%d/%d) · %d hop(s) · %s", len(report.Succeeded), len(report.Succeeded)+len(report.Failed), inst.hopCount, inst.listenAddr)
	} else {
		inst.summary = fmt.Sprintf("Listening on %s (%s, %d hop(s))", inst.listenAddr, inst.protocol, inst.hopCount)
	}
	inst.bindReport = &report
	listenAddrSnap := inst.listenAddr
	hopCountSnap := inst.hopCount
	inst.mu.Unlock()

	if report.Status == "partial" {
		a.appendTunnelLog(inst, "warn", fmt.Sprintf("[WARN] Tunnel [%s] partially bound on 0.0.0.0:%d", displayName, target.ListenPort))
		a.appendTunnelLog(inst, "success", fmt.Sprintf("[INFO]   Bound: %s", strings.Join(report.Succeeded, ", ")))
		for _, f := range report.Failed {
			a.appendTunnelLog(inst, "error", fmt.Sprintf("[ERROR]  Failed: %s (%s)", f.Addr, proxy.EnglishBindReason(f)))
		}
		a.emitBindReport(report)
	} else {
		listenSummary := listenAddrSnap
		if target.ListenAddr == "0.0.0.0" && len(report.Succeeded) > 0 {
			listenSummary = strings.Join(report.Succeeded, ", ")
		}
		a.appendTunnelLog(inst, "success", fmt.Sprintf("[INFO] Tunnel [%s] listening on %s (%s, %d hop(s))", displayName, listenSummary, target.Protocol, hopCountSnap))
	}
	if wasDropped {
		a.appendTunnelLog(inst, "success", fmt.Sprintf("[INFO] Tunnel [%s] reconnected.", displayName))
	}

	inst.mu.Lock()
	snap := inst.snapshotLocked()
	inst.mu.Unlock()

	a.emitTunnelStatus(snap)
	a.emitGlobalStatus()
	go a.pingInstanceOnce(inst, token)
	return snap, nil
}

// PingTunnel 立即触发指定隧道发送一次 keepalive@openssh.com 心跳并返回最新延迟（毫秒）。
func (a *App) PingTunnel(tunnelID string) (int64, error) {
	a.mu.Lock()
	inst := a.instances[tunnelID]
	a.mu.Unlock()
	if inst == nil {
		return -1, errors.New("tunnel is not connected")
	}

	inst.mu.Lock()
	chain := inst.chain
	connected := inst.state == StateConnected
	token := inst.sessionToken
	inst.mu.Unlock()

	if !connected || chain == nil {
		return -1, errors.New("tunnel is not connected")
	}

	rttMs, err := chain.Ping(context.Background())
	if err != nil {
		a.updateTunnelLatency(inst, token, -1)
		return -1, err
	}
	a.updateTunnelLatency(inst, token, rttMs)
	return rttMs, nil
}

// TestHopConnectivity 从第 1 跳按顺序链式拨测直至 targetIndex 节点（不占用本地端口，不干扰运行中隧道）。
func (a *App) TestHopConnectivity(hops []config.HopConfig, targetIndex int) (*ProbeResult, error) {
	if len(hops) == 0 || targetIndex < 0 || targetIndex >= len(hops) {
		return &ProbeResult{
			Success:   false,
			LatencyMs: -1,
			ErrorMsg:  "Invalid hop index",
		}, nil
	}

	chainHops := make([]config.HopConfig, targetIndex+1)
	copy(chainHops, hops[:targetIndex+1])

	baseCtx := a.ctx
	if baseCtx == nil {
		baseCtx = context.Background()
	}

	latencyMs, logReason, err := sshchain.ProbeWithLogReason(baseCtx, chainHops, 8*time.Second)

	targetHop := hops[targetIndex]
	probePort := targetHop.Port
	if probePort <= 0 || probePort > 65535 {
		probePort = 22
	}
	probeHost := strings.TrimSpace(targetHop.Host)
	if probeHost == "" {
		probeHost = "unset"
	}
	probeAddr := net.JoinHostPort(probeHost, strconv.Itoa(probePort))

	a.mu.Lock()
	activeID := a.cfg.ActiveID
	activeInst := a.instances[activeID]
	a.mu.Unlock()

	if err != nil {
		var mismatchInfo *HostKeyMismatchInfo
		var mismatchErr *sshchain.HostKeyMismatchError
		if errors.As(err, &mismatchErr) {
			mismatchInfo = a.registerPendingHostKey(mismatchErr, activeID, "")
		}
		msg := err.Error()
		logMsg := fmt.Sprintf("[ERROR] Probe hop #%d (%s) failed: %s", targetIndex+1, probeAddr, logReason)
		if activeInst != nil {
			a.appendTunnelLog(activeInst, "error", logMsg)
		} else {
			a.appendGlobalLog("error", logMsg)
		}
		return &ProbeResult{
			Success:         false,
			LatencyMs:       -1,
			ErrorMsg:        msg,
			HostKeyMismatch: mismatchInfo,
		}, nil
	}

	okLogMsg := fmt.Sprintf("[INFO] Probe hop #%d (%s) OK (%dms)", targetIndex+1, probeAddr, latencyMs)
	if activeInst != nil {
		a.appendTunnelLog(activeInst, "success", okLogMsg)
	} else {
		a.appendGlobalLog("success", okLogMsg)
	}
	return &ProbeResult{
		Success:   true,
		LatencyMs: latencyMs,
	}, nil
}

func (a *App) pingInstanceOnce(inst *TunnelInstance, token uint64) {
	inst.mu.Lock()
	if inst.sessionToken != token || inst.state != StateConnected || inst.chain == nil {
		inst.mu.Unlock()
		return
	}
	chain := inst.chain
	inst.mu.Unlock()

	rttMs, err := chain.Ping(context.Background())
	if err != nil {
		a.updateTunnelLatency(inst, token, -1)
		return
	}
	a.updateTunnelLatency(inst, token, rttMs)
}

func (a *App) updateTunnelLatency(inst *TunnelInstance, token uint64, rttMs int64) {
	inst.mu.Lock()
	if inst.sessionToken != token || inst.state != StateConnected {
		inst.mu.Unlock()
		return
	}
	recoveredDrop := false
	displayName := strings.TrimSpace(inst.name)
	if displayName == "" {
		displayName = inst.id
	}
	if rttMs >= 0 && inst.isDropped {
		inst.isDropped = false
		inst.lastError = ""
		recoveredDrop = true
	}
	inst.latencyMs = rttMs
	snap := inst.snapshotLocked()
	inst.mu.Unlock()

	if recoveredDrop {
		a.appendTunnelLog(inst, "success", fmt.Sprintf("[INFO] Tunnel [%s] reconnected.", displayName))
		inst.mu.Lock()
		snap = inst.snapshotLocked()
		inst.mu.Unlock()
		a.emitTunnelStatus(snap)
		a.emitGlobalStatus()
		return
	}

	a.emitTunnelStatus(snap)
}

// DisconnectTunnel 仅断开或取消指定 ID 的隧道实例，不影响其他隧道。
func (a *App) DisconnectTunnel(tunnelID string) TunnelStatus {
	a.mu.Lock()
	inst := a.instances[tunnelID]
	a.mu.Unlock()
	if inst == nil {
		return TunnelStatus{ID: tunnelID, State: StateDisconnected, Summary: "Disconnected.", LatencyMs: -1}
	}

	inst.mu.Lock()
	inst.sessionToken++
	wasActive := inst.state == StateConnected || inst.state == StateConnecting
	inst.mu.Unlock()

	a.teardownInstance(inst)

	inst.mu.Lock()
	inst.state = StateDisconnected
	inst.isDropped = false
	inst.hopCount = 0
	inst.lastError = ""
	inst.latencyMs = -1
	inst.bindReport = nil
	inst.summary = "Disconnected."
	snap := inst.snapshotLocked()
	inst.mu.Unlock()

	if wasActive {
		name := strings.TrimSpace(snap.Name)
		if name == "" {
			name = tunnelID
		}
		a.appendTunnelLog(inst, "info", fmt.Sprintf("Tunnel [%s] disconnected cleanly", name))
	}
	a.emitTunnelStatus(snap)
	a.emitGlobalStatus()
	return snap
}

// AcknowledgeTunnelDrop 手动确认并清除指定隧道的异常掉线标记，恢复为常规待机状态。
func (a *App) AcknowledgeTunnelDrop(tunnelID string) TunnelStatus {
	a.mu.Lock()
	inst := a.instances[tunnelID]
	a.mu.Unlock()
	if inst == nil {
		return TunnelStatus{ID: tunnelID, State: StateDisconnected, Summary: "Disconnected.", LatencyMs: -1}
	}

	inst.mu.Lock()
	inst.isDropped = false
	if inst.state == StateError {
		inst.state = StateDisconnected
		inst.lastError = ""
		inst.latencyMs = -1
		inst.hostKeyMismatch = nil
		inst.summary = "Disconnected."
	}
	snap := inst.snapshotLocked()
	inst.mu.Unlock()

	a.emitTunnelStatus(snap)
	a.emitGlobalStatus()
	return snap
}

// ConnectAll 保存配置后并发启动所有未处于运行/连接中的隧道。
func (a *App) ConnectAll(cfg config.AppConfig) GlobalStatus {
	cfg.Normalize()
	if err := config.Save(cfg); err != nil {
		a.appendGlobalLog("warn", "Auto-save config failed: "+err.Error())
	}

	a.mu.Lock()
	a.cfg = cfg
	a.syncInstancesLocked(cfg)
	a.mu.Unlock()

	var wg sync.WaitGroup
	for _, t := range cfg.Tunnels {
		inst := a.getOrCreateInstance(t)
		inst.mu.Lock()
		busy := inst.state == StateConnected || inst.state == StateConnecting
		inst.mu.Unlock()
		if busy {
			continue
		}

		target := t
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = a.connectSingleTunnel(target)
		}()
	}
	wg.Wait()
	return a.GetAllStatus()
}

// DisconnectAll 并发断开所有正在运行或连接中的隧道实例。
func (a *App) DisconnectAll() GlobalStatus {
	a.mu.Lock()
	ids := make([]string, 0, len(a.instances))
	for id := range a.instances {
		ids = append(ids, id)
	}
	a.mu.Unlock()

	var wg sync.WaitGroup
	for _, id := range ids {
		tid := id
		wg.Add(1)
		go func() {
			defer wg.Done()
			a.DisconnectTunnel(tid)
		}()
	}
	wg.Wait()
	return a.GetAllStatus()
}

func (a *App) teardownInstance(inst *TunnelInstance) {
	inst.mu.Lock()
	cancel := inst.cancelDial
	srv := inst.proxySrv
	listeners := inst.listeners
	chain := inst.chain
	inst.cancelDial = nil
	inst.proxySrv = nil
	inst.listeners = nil
	inst.chain = nil
	inst.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if srv != nil {
		srv.Close()
	}
	proxy.CloseListeners(listeners)
	if chain != nil {
		chain.Close()
	}
}

func (a *App) handleUnexpectedDisconnect(inst *TunnelInstance, token uint64, hopIdx int, err error) {
	inst.mu.Lock()
	if inst.sessionToken != token || inst.state != StateConnected {
		inst.mu.Unlock()
		return
	}
	srv := inst.proxySrv
	listeners := inst.listeners
	chain := inst.chain
	inst.proxySrv = nil
	inst.listeners = nil
	inst.chain = nil
	inst.state = StateError
	inst.isDropped = true
	inst.hopCount = 0
	inst.latencyMs = -1
	msg := fmt.Sprintf("Hop #%d disconnected unexpectedly: %v", hopIdx, err)
	inst.lastError = msg
	inst.summary = msg
	inst.mu.Unlock()

	if srv != nil {
		srv.Close()
	}
	proxy.CloseListeners(listeners)
	if chain != nil {
		chain.Close()
	}

	a.appendTunnelLog(inst, "error", msg)

	inst.mu.Lock()
	if inst.sessionToken != token || inst.state != StateError {
		inst.mu.Unlock()
		return
	}
	snap := inst.snapshotLocked()
	inst.mu.Unlock()

	a.emitTunnelStatus(snap)
	a.emitGlobalStatus()
}

func formatLogLine(level, msg string) string {
	if strings.HasPrefix(msg, "[INFO]") || strings.HasPrefix(msg, "[WARN]") || strings.HasPrefix(msg, "[ERROR]") {
		return msg
	}
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "error":
		return "[ERROR] " + msg
	case "warn":
		return "[WARN] " + msg
	default:
		return "[INFO] " + msg
	}
}

func (a *App) appendTunnelLog(inst *TunnelInstance, level, msg string) {
	entry := LogEntry{
		Time:     time.Now().Format("15:04:05"),
		Level:    level,
		Message:  formatLogLine(level, msg),
		TunnelID: inst.id,
	}

	inst.mu.Lock()
	if len(inst.logs) >= 100 {
		copy(inst.logs, inst.logs[1:])
		inst.logs[len(inst.logs)-1] = entry
	} else {
		inst.logs = append(inst.logs, entry)
	}
	inst.mu.Unlock()

	if a.ctx != nil && !a.windowHidden.Load() {
		runtime.EventsEmit(a.ctx, "tunnel:log", entry)
	}
}

func (a *App) appendGlobalLog(level, msg string) {
	entry := LogEntry{
		Time:    time.Now().Format("15:04:05"),
		Level:   level,
		Message: formatLogLine(level, msg),
	}

	a.mu.Lock()
	if len(a.globalLogs) >= 50 {
		copy(a.globalLogs, a.globalLogs[1:])
		a.globalLogs[len(a.globalLogs)-1] = entry
	} else {
		a.globalLogs = append(a.globalLogs, entry)
	}
	a.mu.Unlock()
}

func (a *App) emitTunnelStatus(snap TunnelStatus) {
	if a.ctx == nil || a.windowHidden.Load() {
		return
	}
	runtime.EventsEmit(a.ctx, "tunnel:status", snap)
}

func (a *App) emitGlobalStatus() {
	if a.ctx == nil || a.windowHidden.Load() {
		return
	}
	runtime.EventsEmit(a.ctx, "global:status", a.GetAllStatus())
}

func (a *App) emitBindReport(report proxy.BindReport) {
	if a.ctx == nil {
		return
	}
	runtime.EventsEmit(a.ctx, "tunnel:bind-report", report)
}

func (a *App) registerPendingHostKey(mismatch *sshchain.HostKeyMismatchError, tunnelID, tunnelName string) *HostKeyMismatchInfo {
	if mismatch == nil || mismatch.Key == nil {
		return nil
	}
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return nil
	}
	token := hex.EncodeToString(raw[:])
	now := time.Now()

	existing := append([]string(nil), mismatch.ExistingFingerprints...)
	normHost := mismatch.NormalizedHost
	if normHost == "" {
		normHost = mismatch.Host
	}

	a.mu.Lock()
	if a.pendingHostKeys == nil {
		a.pendingHostKeys = make(map[string]pendingHostKey)
	}
	for k, v := range a.pendingHostKeys {
		if now.After(v.expiresAt) {
			delete(a.pendingHostKeys, k)
		}
	}
	for len(a.pendingHostKeys) >= 32 {
		var oldestKey string
		var oldestTime time.Time
		for k, v := range a.pendingHostKeys {
			if oldestKey == "" || v.expiresAt.Before(oldestTime) {
				oldestKey = k
				oldestTime = v.expiresAt
			}
		}
		if oldestKey == "" {
			break
		}
		delete(a.pendingHostKeys, oldestKey)
	}
	a.pendingHostKeys[token] = pendingHostKey{
		host:           mismatch.Host,
		normalizedHost: normHost,
		keyType:        mismatch.KeyType,
		fingerprint:    mismatch.GotFingerprint,
		key:            mismatch.Key,
		knownHostsPath: mismatch.KnownHostsPath,
		tunnelID:       tunnelID,
		expiresAt:      now.Add(5 * time.Minute),
	}
	a.mu.Unlock()

	return &HostKeyMismatchInfo{
		Token:                token,
		HopIndex:             mismatch.HopIndex,
		Host:                 mismatch.Host,
		NormalizedHost:       normHost,
		KeyType:              mismatch.KeyType,
		GotFingerprint:       mismatch.GotFingerprint,
		ExistingFingerprints: existing,
		TunnelID:             tunnelID,
		TunnelName:           tunnelName,
	}
}

// ResolveHostKeyMismatch 按操作者确认的模式（append 共存 或 replace 替换）处理待确认的主机指纹冲突。
func (a *App) ResolveHostKeyMismatch(token, mode string) error {
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode != "append" && mode != "replace" {
		return fmt.Errorf("invalid host key resolution mode: %q", mode)
	}
	token = strings.TrimSpace(token)
	if token == "" {
		return errors.New("host key confirmation token is required")
	}

	a.mu.Lock()
	entry, ok := a.pendingHostKeys[token]
	if ok {
		delete(a.pendingHostKeys, token)
	}
	inst := a.instances[entry.tunnelID]
	a.mu.Unlock()

	if !ok || entry.key == nil {
		return errors.New("host key confirmation request not found or already used")
	}
	if time.Now().After(entry.expiresAt) {
		return errors.New("host key confirmation request expired; please retry connection")
	}

	khPath := entry.knownHostsPath
	if khPath == "" {
		var err error
		khPath, err = sshchain.KnownHostsPath()
		if err != nil {
			return err
		}
	}

	if mode == "append" {
		if err := sshchain.AppendKnownHostKey(khPath, entry.normalizedHost, entry.key); err != nil {
			return err
		}
	} else {
		if err := sshchain.ReplaceKnownHostKey(khPath, entry.normalizedHost, entry.key); err != nil {
			return err
		}
	}

	if inst != nil {
		inst.mu.Lock()
		if inst.hostKeyMismatch != nil && inst.hostKeyMismatch.Token == token {
			inst.hostKeyMismatch = nil
		}
		inst.mu.Unlock()
	}

	var logMsg string
	if mode == "append" {
		logMsg = fmt.Sprintf("[WARN] Trusted additional SSH host key for %s (%s); coexists with existing fingerprint(s).", entry.host, entry.fingerprint)
	} else {
		logMsg = fmt.Sprintf("[WARN] Replaced SSH host key for %s with %s (old record(s) removed).", entry.host, entry.fingerprint)
	}
	if inst != nil {
		a.appendTunnelLog(inst, "warn", logMsg)
	} else {
		a.appendGlobalLog("warn", logMsg)
	}
	return nil
}

// ListKnownHosts 返回 ~/.hopsock/known_hosts 中已钉选的主机指纹列表。
func (a *App) ListKnownHosts() ([]sshchain.KnownHostEntry, error) {
	path, err := sshchain.KnownHostsPath()
	if err != nil {
		return nil, err
	}
	return sshchain.ListKnownHosts(path)
}

// DeleteKnownHost 从 ~/.hopsock/known_hosts 中移除指定主机（及可选指纹）的记录。
func (a *App) DeleteKnownHost(host, fingerprint string) error {
	path, err := sshchain.KnownHostsPath()
	if err != nil {
		return err
	}
	if err := sshchain.RemoveKnownHostKey(path, host, fingerprint); err != nil {
		return err
	}
	if strings.TrimSpace(fingerprint) != "" {
		a.appendGlobalLog("info", fmt.Sprintf("[INFO] Removed known_hosts entry for %s (%s).", strings.TrimSpace(host), strings.TrimSpace(fingerprint)))
	} else {
		a.appendGlobalLog("info", fmt.Sprintf("[INFO] Removed all known_hosts entries for %s.", strings.TrimSpace(host)))
	}
	return nil
}
