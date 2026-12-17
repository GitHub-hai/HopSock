package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"net"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/crypto/ssh"

	"hopsock/internal/config"
	"hopsock/internal/proxy"
	"hopsock/internal/sshchain"
)

func startAppTestSSH(t *testing.T, user, password string) (string, int) {
	t.Helper()
	_, hostPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("gen host key: %v", err)
	}
	signer, err := ssh.NewSignerFromKey(hostPriv)
	if err != nil {
		t.Fatalf("signer: %v", err)
	}
	srvCfg := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if c.User() == user && string(pass) == password {
				return nil, nil
			}
			return nil, fmt.Errorf("unauthorized")
		},
	}
	srvCfg.AddHostKey(signer)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen ssh: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	go func() {
		for {
			raw, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				sc, chans, reqs, err := ssh.NewServerConn(c, srvCfg)
				if err != nil {
					return
				}
				defer sc.Close()
				go func() {
					for r := range reqs {
						if r.WantReply {
							_ = r.Reply(true, nil)
						}
					}
				}()
				for ch := range chans {
					_ = ch.Reject(ssh.UnknownChannelType, "unsupported")
				}
			}(raw)
		}
	}()

	host, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)
	return host, port
}

func reserveFreePort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("reserve port: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()
	return port
}

func TestMultiTunnelConcurrentIsolationAndPortConflict(t *testing.T) {
	// 隔离用户家目录，避免测试写入真实 ~/.hopsock
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOME", t.TempDir())

	h1, p1 := startAppTestSSH(t, "u1", "pw1")
	h2, p2 := startAppTestSSH(t, "u2", "pw2")

	lp1 := reserveFreePort(t)
	lp2 := reserveFreePort(t)
	if lp1 == lp2 {
		lp2 = lp1 + 1
	}

	app := NewApp()
	t.Cleanup(func() {
		app.DisconnectAll()
	})

	cfg := config.AppConfig{
		ActiveID: "t1",
		Tunnels: []config.TunnelConfig{
			{
				ID:         "t1",
				Name:       "隧道A",
				ListenAddr: "127.0.0.1",
				ListenPort: lp1,
				Protocol:   config.ProtoMixed,
				Hops: []config.HopConfig{
					{ID: "h1", Host: h1, Port: p1, Username: "u1", AuthType: config.AuthPassword, Password: "pw1"},
				},
			},
			{
				ID:         "t2",
				Name:       "隧道B",
				ListenAddr: "127.0.0.1",
				ListenPort: lp2,
				Protocol:   config.ProtoSOCKS5,
				Hops: []config.HopConfig{
					{ID: "h2", Host: h2, Port: p2, Username: "u2", AuthType: config.AuthPassword, Password: "pw2"},
				},
			},
			{
				ID:         "t3-conflict",
				Name:       "冲突测试",
				ListenAddr: "127.0.0.1",
				ListenPort: lp1, // 故意与 t1 冲突
				Protocol:   config.ProtoHTTP,
				Hops: []config.HopConfig{
					{ID: "h3", Host: h2, Port: p2, Username: "u2", AuthType: config.AuthPassword, Password: "pw2"},
				},
			},
		},
	}

	st1, err := app.ConnectTunnel("t1", cfg)
	if err != nil || st1.State != StateConnected {
		t.Fatalf("ConnectTunnel t1 failed: state=%s err=%v", st1.State, err)
	}

	st2, err := app.ConnectTunnel("t2", cfg)
	if err != nil || st2.State != StateConnected {
		t.Fatalf("ConnectTunnel t2 failed: state=%s err=%v", st2.State, err)
	}

	gs := app.GetAllStatus()
	if gs.RunningCount != 2 {
		t.Fatalf("expected RunningCount=2, got %d", gs.RunningCount)
	}

	// 验证端口冲突拦截
	st3, err := app.ConnectTunnel("t3-conflict", cfg)
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "already in use") || st3.State != StateError {
		t.Fatalf("expected port conflict error, got state=%s err=%v", st3.State, err)
	}

	// 验证单路断开隔离：断开 t1 后 t2 仍保持连接
	st1After := app.DisconnectTunnel("t1")
	if st1After.State != StateDisconnected {
		t.Fatalf("expected t1 disconnected, got %s", st1After.State)
	}

	gsAfter := app.GetAllStatus()
	if gsAfter.RunningCount != 1 || gsAfter.Tunnels["t2"].State != StateConnected {
		t.Fatalf("expected t2 still connected, got %+v", gsAfter)
	}

	// 全部断开
	gsFinal := app.DisconnectAll()
	if gsFinal.RunningCount != 0 {
		t.Fatalf("expected RunningCount=0 after DisconnectAll, got %d", gsFinal.RunningCount)
	}
}

func TestTrayIconEmbeddedAndLifecycleSafety(t *testing.T) {
	if len(trayIcon) == 0 {
		t.Fatal("expected embedded trayIcon to be non-empty")
	}
	if runtime.GOOS == "windows" {
		if !bytes.HasPrefix(trayIcon, []byte{0x00, 0x00, 0x01, 0x00}) {
			t.Fatalf("expected Windows trayIcon to start with ICO header, got %x", trayIcon[:min(4, len(trayIcon))])
		}
	} else {
		if !bytes.HasPrefix(trayIcon, []byte{0x89, 'P', 'N', 'G'}) {
			t.Fatalf("expected non-Windows trayIcon to start with PNG header, got %x", trayIcon[:min(4, len(trayIcon))])
		}
	}

	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOME", t.TempDir())

	h1, p1 := startAppTestSSH(t, "u1", "pw1")
	lp1 := reserveFreePort(t)

	app := NewApp()
	t.Cleanup(func() {
		app.DisconnectAll()
	})

	// ctx 为 nil 时托盘显隐与最小化方法应安全返回不 panic
	app.HideToTray()
	app.MinimiseWindow()
	app.ShowMainWindow()

	cfg := config.AppConfig{
		ActiveID: "t1",
		Tunnels: []config.TunnelConfig{
			{
				ID:         "t1",
				Name:       "托盘退出测试",
				ListenAddr: "127.0.0.1",
				ListenPort: lp1,
				Protocol:   config.ProtoMixed,
				Hops: []config.HopConfig{
					{ID: "h1", Host: h1, Port: p1, Username: "u1", AuthType: config.AuthPassword, Password: "pw1"},
				},
			},
		},
	}

	st, err := app.ConnectTunnel("t1", cfg)
	if err != nil || st.State != StateConnected {
		t.Fatalf("ConnectTunnel failed: state=%s err=%v", st.State, err)
	}

	app.QuitApp()
	app.QuitApp() // 幂等重复调用不应 panic 或死锁

	if !app.isQuitting.Load() {
		t.Fatal("expected isQuitting to be true after QuitApp")
	}
	if gs := app.GetAllStatus(); gs.RunningCount != 0 {
		t.Fatalf("expected all tunnels disconnected after QuitApp, got RunningCount=%d", gs.RunningCount)
	}
}

func TestPingTunnelAndLatencyReset(t *testing.T) {
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOME", t.TempDir())

	h1, p1 := startAppTestSSH(t, "u1", "pw1")
	lp1 := reserveFreePort(t)

	app := NewApp()
	t.Cleanup(func() {
		app.DisconnectAll()
	})

	cfg := config.AppConfig{
		ActiveID: "t1",
		Tunnels: []config.TunnelConfig{
			{
				ID:         "t1",
				Name:       "延迟测试",
				ListenAddr: "127.0.0.1",
				ListenPort: lp1,
				Protocol:   config.ProtoMixed,
				Hops: []config.HopConfig{
					{ID: "h1", Host: h1, Port: p1, Username: "u1", AuthType: config.AuthPassword, Password: "pw1"},
				},
			},
		},
	}

	st, err := app.ConnectTunnel("t1", cfg)
	if err != nil || st.State != StateConnected {
		t.Fatalf("ConnectTunnel failed: state=%s err=%v", st.State, err)
	}

	rtt, err := app.PingTunnel("t1")
	if err != nil || rtt < 0 {
		t.Fatalf("PingTunnel failed: rtt=%d err=%v", rtt, err)
	}

	gs := app.GetAllStatus()
	if gs.Tunnels["t1"].LatencyMs != rtt {
		t.Fatalf("expected LatencyMs=%d, got %d", rtt, gs.Tunnels["t1"].LatencyMs)
	}

	disc := app.DisconnectTunnel("t1")
	if disc.LatencyMs != -1 {
		t.Fatalf("expected LatencyMs=-1 after disconnect, got %d", disc.LatencyMs)
	}

	if rttAfter, err := app.PingTunnel("t1"); err == nil || rttAfter != -1 {
		t.Fatalf("expected PingTunnel while disconnected to fail with -1, got rtt=%d err=%v", rttAfter, err)
	}
}

func TestBeforeCloseActionHandling(t *testing.T) {
	app := NewApp()

	// 未设置 close_action 时应拦截关闭（返回 true）且不置位 isQuitting
	app.mu.Lock()
	app.cfg.CloseAction = config.CloseActionAsk
	app.mu.Unlock()
	if prevent := app.beforeClose(nil); !prevent || app.isQuitting.Load() {
		t.Fatalf("expected close_action=\"\" to prevent close without quitting, got prevent=%v quitting=%v", prevent, app.isQuitting.Load())
	}

	// close_action="tray" 时应拦截关闭（返回 true）且不置位 isQuitting
	app.mu.Lock()
	app.cfg.CloseAction = config.CloseActionTray
	app.mu.Unlock()
	if prevent := app.beforeClose(nil); !prevent || app.isQuitting.Load() {
		t.Fatalf("expected close_action=\"tray\" to prevent close without quitting, got prevent=%v quitting=%v", prevent, app.isQuitting.Load())
	}

	// close_action="quit" 时应放行关闭（返回 false）并置位 isQuitting
	app.mu.Lock()
	app.cfg.CloseAction = config.CloseActionQuit
	app.mu.Unlock()
	if prevent := app.beforeClose(nil); prevent || !app.isQuitting.Load() {
		t.Fatalf("expected close_action=\"quit\" to allow close and set isQuitting, got prevent=%v quitting=%v", prevent, app.isQuitting.Load())
	}

	// 托盘右键触发 QuitApp（isQuitting=true）时，即使 close_action="tray" 也应直接放行退出
	app.mu.Lock()
	app.cfg.CloseAction = config.CloseActionTray
	app.mu.Unlock()
	if prevent := app.beforeClose(nil); prevent {
		t.Fatalf("expected isQuitting=true to bypass tray intercept and allow close")
	}
}

func TestHopConnectivityBinding(t *testing.T) {
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOME", t.TempDir())

	h1, p1 := startAppTestSSH(t, "u1", "pw1")
	app := NewApp()

	// 越界索引应安全返回失败结果
	badRes, err := app.TestHopConnectivity(nil, 0)
	if err != nil || badRes == nil || badRes.Success || badRes.ErrorMsg == "" {
		t.Fatalf("expected invalid index ProbeResult error, got res=%+v err=%v", badRes, err)
	}

	// 单跳拨测成功
	okRes, err := app.TestHopConnectivity([]config.HopConfig{
		{ID: "h1", Host: h1, Port: p1, Username: "u1", AuthType: config.AuthPassword, Password: "pw1"},
	}, 0)
	if err != nil || okRes == nil || !okRes.Success || okRes.LatencyMs < 0 {
		t.Fatalf("expected TestHopConnectivity success, got res=%+v err=%v", okRes, err)
	}

	// 密码错误应返回失败详情
	failRes, err := app.TestHopConnectivity([]config.HopConfig{
		{ID: "h1", Host: h1, Port: p1, Username: "u1", AuthType: config.AuthPassword, Password: "wrong"},
	}, 0)
	if err != nil || failRes == nil || failRes.Success || !strings.Contains(strings.ToLower(failRes.ErrorMsg), "authentication failed") {
		t.Fatalf("expected auth failure ProbeResult, got res=%+v err=%v", failRes, err)
	}
}

func TestSaveConfigPreservesWindowGeometry(t *testing.T) {
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOME", t.TempDir())

	app := NewApp()
	app.mu.Lock()
	app.cfg.WindowWidth = 620
	app.cfg.WindowHeight = 880
	app.cfg.WindowMaximized = true
	incoming := app.cfg.Clone()
	app.mu.Unlock()

	// 模拟前端 SaveConfig 未携带窗口尺寸（零值）时，不应覆盖后端记录的尺寸与最大化状态
	incoming.WindowWidth = 0
	incoming.WindowHeight = 0
	incoming.WindowMaximized = false
	if err := app.SaveConfig(incoming); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}

	got := app.GetConfig()
	if got.WindowWidth != 620 || got.WindowHeight != 880 || !got.WindowMaximized {
		t.Fatalf("expected preserved window geometry (620, 880, true), got (%d, %d, %v)", got.WindowWidth, got.WindowHeight, got.WindowMaximized)
	}
}

func TestComputeMaxWindowBounds(t *testing.T) {
	// 当前屏幕优先：1920x1080 -> 900x1032
	sPrimary := wailsruntime.Screen{IsPrimary: true}
	sPrimary.Size.Width = 2560
	sPrimary.Size.Height = 1440
	sCurrent := wailsruntime.Screen{IsCurrent: true}
	sCurrent.Size.Width = 1920
	sCurrent.Size.Height = 1080
	w, h := computeMaxWindowBounds([]wailsruntime.Screen{sPrimary, sCurrent})
	if w != 900 || h != 1032 {
		t.Fatalf("expected (900, 1032) for current 1920x1080 screen, got (%d, %d)", w, h)
	}

	// 小屏钳位：800x600 -> 800x650（高度不低于 MinWindowHeight）
	sw, sh := computeMaxWindowBounds([]wailsruntime.Screen{
		{IsPrimary: true, Width: 800, Height: 600},
	})
	if sw != 800 || sh != config.MinWindowHeight {
		t.Fatalf("expected clamped (800, %d), got (%d, %d)", config.MinWindowHeight, sw, sh)
	}

	// 空屏幕列表回退默认值
	dw, dh := computeMaxWindowBounds(nil)
	if dw != 900 || dh != 900 {
		t.Fatalf("expected fallback (900, 900), got (%d, %d)", dw, dh)
	}
}

func TestClampNormalWindowSize(t *testing.T) {
	// 合法尺寸保持不变
	w, h := clampNormalWindowSize(500, 800, 900, 1032)
	if w != 500 || h != 800 {
		t.Fatalf("expected (500, 800), got (%d, %d)", w, h)
	}

	// 过小钳位至 380x650
	w, h = clampNormalWindowSize(200, 400, 900, 1032)
	if w != config.MinWindowWidth || h != config.MinWindowHeight {
		t.Fatalf("expected min (%d, %d), got (%d, %d)", config.MinWindowWidth, config.MinWindowHeight, w, h)
	}

	// 超宽超高钳位至 maxW x maxH
	w, h = clampNormalWindowSize(1280, 1200, 900, 860)
	if w != 900 || h != 860 {
		t.Fatalf("expected max (900, 860), got (%d, %d)", w, h)
	}
}

func TestUpdateWindowGeometryPreservesNormalSizeOnMaximize(t *testing.T) {
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOME", t.TempDir())

	app := NewApp()
	app.mu.Lock()
	app.cfg.WindowWidth = 540
	app.cfg.WindowHeight = 820
	app.cfg.WindowMaximized = false
	app.mu.Unlock()

	// 最大化时传入的尺寸仅在普通宽高缺失时兜底，不应覆盖已有普通尺寸
	app.updateWindowGeometry(900, 1032, true, false)
	got := app.GetConfig()
	if got.WindowWidth != 540 || got.WindowHeight != 820 || !got.WindowMaximized {
		t.Fatalf("expected normal size (540, 820) preserved on maximize, got (%d, %d, %v)", got.WindowWidth, got.WindowHeight, got.WindowMaximized)
	}
}

func TestBindFirstAndRollbackOnSSHFailure(t *testing.T) {
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOME", t.TempDir())

	h1, p1 := startAppTestSSH(t, "u1", "pw1")
	lp := reserveFreePort(t)

	// 1. 占用 127.0.0.1:lp，验证先绑端口失败立即返回（不等待 SSH 超时）
	occupier, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", lp))
	if err != nil {
		t.Fatalf("occupy port: %v", err)
	}
	defer occupier.Close()

	app := NewApp()
	t.Cleanup(func() {
		app.DisconnectAll()
	})

	cfgFail := config.AppConfig{
		ActiveID: "t-occupied",
		Tunnels: []config.TunnelConfig{
			{
				ID:         "t-occupied",
				Name:       "占用测试",
				ListenAddr: "127.0.0.1",
				ListenPort: lp,
				Protocol:   config.ProtoMixed,
				Hops: []config.HopConfig{
					// 不可达地址，如果没先绑端口会等待 10s 超时
					{ID: "h1", Host: "203.0.113.1", Port: 22, Username: "u1", AuthType: config.AuthPassword, Password: "pw1"},
				},
			},
		},
	}

	stFail, bindErr := app.ConnectTunnel("t-occupied", cfgFail)
	if bindErr == nil || stFail.State != StateError || stFail.BindReport == nil || stFail.BindReport.Status != "failed" {
		t.Fatalf("expected immediate failed BindReport, got state=%s report=%+v err=%v", stFail.State, stFail.BindReport, bindErr)
	}
	if len(stFail.Logs) == 0 || !strings.Contains(stFail.Logs[len(stFail.Logs)-1].Message, "[ERROR] Tunnel [") || !strings.Contains(stFail.Logs[len(stFail.Logs)-1].Message, "address already in use") {
		t.Fatalf("expected English [ERROR] log entry with address already in use, got %+v", stFail.Logs)
	}

	// 验证拨测成功与失败日志均输出标准英文格式
	app.mu.Lock()
	app.cfg.ActiveID = "t-occupied"
	app.mu.Unlock()
	if probeOK, err := app.TestHopConnectivity([]config.HopConfig{
		{ID: "h1", Host: h1, Port: p1, Username: "u1", AuthType: config.AuthPassword, Password: "pw1"},
	}, 0); err != nil || !probeOK.Success {
		t.Fatalf("expected probe success, got %+v err=%v", probeOK, err)
	}
	if probeFail, err := app.TestHopConnectivity([]config.HopConfig{
		{ID: "h1", Host: h1, Port: p1, Username: "u1", AuthType: config.AuthPassword, Password: "wrong"},
	}, 0); err != nil || probeFail.Success {
		t.Fatalf("expected probe failure, got %+v err=%v", probeFail, err)
	}
	gsProbe := app.GetAllStatus()
	probeLogs := gsProbe.Tunnels["t-occupied"].Logs
	var sawProbeOK, sawProbeErr bool
	for _, entry := range probeLogs {
		if strings.Contains(entry.Message, "[INFO] Probe hop #1") && strings.Contains(entry.Message, ") OK (") {
			sawProbeOK = true
		}
		if strings.Contains(entry.Message, "[ERROR] Probe hop #1") && strings.Contains(entry.Message, "ssh authentication failed") {
			sawProbeErr = true
		}
	}
	if !sawProbeOK || !sawProbeErr {
		t.Fatalf("expected English probe logs, got %+v", probeLogs)
	}

	// 2. 端口空闲但 SSH 密码错误，验证预先绑定的本地端口必须完全回滚释放
	freePort := reserveFreePort(t)
	cfgSSHFail := config.AppConfig{
		ActiveID: "t-ssh-fail",
		Tunnels: []config.TunnelConfig{
			{
				ID:         "t-ssh-fail",
				Name:       "回滚测试",
				ListenAddr: "127.0.0.1",
				ListenPort: freePort,
				Protocol:   config.ProtoMixed,
				Hops: []config.HopConfig{
					{ID: "h1", Host: h1, Port: p1, Username: "u1", AuthType: config.AuthPassword, Password: "wrong"},
				},
			},
		},
	}
	stSSH, sshErr := app.ConnectTunnel("t-ssh-fail", cfgSSHFail)
	if sshErr == nil || stSSH.State != StateError {
		t.Fatalf("expected SSH error, got state=%s err=%v", stSSH.State, sshErr)
	}
	reLn, reErr := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", freePort))
	if reErr != nil {
		t.Fatalf("expected pre-bound port %d rolled back and released after SSH failure: %v", freePort, reErr)
	}
	_ = reLn.Close()

	// 3. 若本机存在除 127.0.0.1 外的活跃 IPv4 网口，验证 0.0.0.0 部分网卡绑定与断开释放
	if len(proxy.CollectUpIPv4Addrs()) > 1 {
		cfgPartial := config.AppConfig{
			ActiveID: "t-partial",
			Tunnels: []config.TunnelConfig{
				{
					ID:         "t-partial",
					Name:       "多网卡部分监听",
					ListenAddr: "0.0.0.0",
					ListenPort: lp, // 127.0.0.1:lp 仍被 occupier 占用
					Protocol:   config.ProtoMixed,
					Hops: []config.HopConfig{
						{ID: "h1", Host: h1, Port: p1, Username: "u1", AuthType: config.AuthPassword, Password: "pw1"},
					},
				},
			},
		}
		stPartial, partialErr := app.ConnectTunnel("t-partial", cfgPartial)
		if partialErr != nil || stPartial.State != StateConnected || stPartial.BindReport == nil || stPartial.BindReport.Status != "partial" {
			t.Fatalf("expected partial connected BindReport, got state=%s report=%+v err=%v", stPartial.State, stPartial.BindReport, partialErr)
		}
		var sawWarn, sawBound, sawFailed bool
		for _, entry := range stPartial.Logs {
			if strings.Contains(entry.Message, "[WARN] Tunnel [") && strings.Contains(entry.Message, "partially bound") {
				sawWarn = true
			}
			if strings.Contains(entry.Message, "[INFO]   Bound:") {
				sawBound = true
			}
			if strings.Contains(entry.Message, "[ERROR]  Failed:") && strings.Contains(entry.Message, "address already in use") {
				sawFailed = true
			}
		}
		if !sawWarn || !sawBound || !sawFailed {
			t.Fatalf("expected English partial bind logs ([WARN]/[INFO]   Bound:/[ERROR]  Failed:), got %+v", stPartial.Logs)
		}

		// 验证断开后所有成功绑定的网卡端口均可重新监听
		app.DisconnectTunnel("t-partial")
		for _, ep := range stPartial.BindReport.Succeeded {
			chkLn, chkErr := net.Listen("tcp", ep)
			if chkErr != nil {
				t.Fatalf("expected partial listener %s released on disconnect: %v", ep, chkErr)
			}
			_ = chkLn.Close()
		}
	}
}

func startControllableTestSSH(t *testing.T, user, password string) (string, int, func()) {
	t.Helper()
	_, hostPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("gen host key: %v", err)
	}
	signer, err := ssh.NewSignerFromKey(hostPriv)
	if err != nil {
		t.Fatalf("signer: %v", err)
	}
	srvCfg := &ssh.ServerConfig{
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if c.User() == user && string(pass) == password {
				return nil, nil
			}
			return nil, fmt.Errorf("unauthorized")
		},
	}
	srvCfg.AddHostKey(signer)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen ssh: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	var mu sync.Mutex
	var activeConns []net.Conn

	go func() {
		for {
			raw, err := ln.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			activeConns = append(activeConns, raw)
			mu.Unlock()
			go func(c net.Conn) {
				defer c.Close()
				sc, chans, reqs, err := ssh.NewServerConn(c, srvCfg)
				if err != nil {
					return
				}
				defer sc.Close()
				go func() {
					for r := range reqs {
						if r.WantReply {
							_ = r.Reply(true, nil)
						}
					}
				}()
				for ch := range chans {
					_ = ch.Reject(ssh.UnknownChannelType, "unsupported")
				}
			}(raw)
		}
	}()

	dropAll := func() {
		mu.Lock()
		conns := append([]net.Conn(nil), activeConns...)
		activeConns = nil
		mu.Unlock()
		for _, c := range conns {
			_ = c.Close()
		}
	}

	host, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)
	return host, port, dropAll
}

func TestUnexpectedDropVsManualDisconnect(t *testing.T) {
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOME", t.TempDir())

	h1, p1, _ := startControllableTestSSH(t, "u1", "pw1")
	h2, p2, dropSSH2 := startControllableTestSSH(t, "u2", "pw2")

	lp1 := reserveFreePort(t)
	lp2 := reserveFreePort(t)
	if lp1 == lp2 {
		lp2 = lp1 + 1
	}

	app := NewApp()
	t.Cleanup(func() {
		app.DisconnectAll()
	})

	cfg := config.AppConfig{
		ActiveID: "t1",
		Tunnels: []config.TunnelConfig{
			{
				ID:         "t1",
				Name:       "手动断开",
				ListenAddr: "127.0.0.1",
				ListenPort: lp1,
				Protocol:   config.ProtoMixed,
				Hops: []config.HopConfig{
					{ID: "h1", Host: h1, Port: p1, Username: "u1", AuthType: config.AuthPassword, Password: "pw1"},
				},
			},
			{
				ID:         "t2",
				Name:       "异常掉线",
				ListenAddr: "127.0.0.1",
				ListenPort: lp2,
				Protocol:   config.ProtoMixed,
				Hops: []config.HopConfig{
					{ID: "h2", Host: h2, Port: p2, Username: "u2", AuthType: config.AuthPassword, Password: "pw2"},
				},
			},
		},
	}

	st1, err := app.ConnectTunnel("t1", cfg)
	if err != nil || st1.State != StateConnected || st1.IsDropped {
		t.Fatalf("ConnectTunnel t1 failed: state=%s dropped=%v err=%v", st1.State, st1.IsDropped, err)
	}
	st2, err := app.ConnectTunnel("t2", cfg)
	if err != nil || st2.State != StateConnected || st2.IsDropped {
		t.Fatalf("ConnectTunnel t2 failed: state=%s dropped=%v err=%v", st2.State, st2.IsDropped, err)
	}

	// 1. 主动断开 t1：恢复灰色待机态且 IsDropped=false
	disc1 := app.DisconnectTunnel("t1")
	if disc1.State != StateDisconnected || disc1.IsDropped {
		t.Fatalf("expected manual disconnect IsDropped=false, got state=%s dropped=%v", disc1.State, disc1.IsDropped)
	}

	// 2. 服务端强制断开 t2 的底层 SSH TCP 连接：应被标记为 StateError + IsDropped=true
	dropSSH2()
	var st2Dropped TunnelStatus
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		gs := app.GetAllStatus()
		st2Dropped = gs.Tunnels["t2"]
		if st2Dropped.State == StateError && st2Dropped.IsDropped {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	if st2Dropped.State != StateError || !st2Dropped.IsDropped {
		t.Fatalf("expected unexpected drop to set StateError + IsDropped=true, got state=%s dropped=%v", st2Dropped.State, st2Dropped.IsDropped)
	}

	// 3. 手动确认清除掉线状态：恢复 StateDisconnected + IsDropped=false
	ack := app.AcknowledgeTunnelDrop("t2")
	if ack.State != StateDisconnected || ack.IsDropped {
		t.Fatalf("expected AcknowledgeTunnelDrop to clear drop, got state=%s dropped=%v", ack.State, ack.IsDropped)
	}

	// 4. 再次连接 -> 再次强制掉线 -> 重新连接成功应自动清除 IsDropped
	st2, err = app.ConnectTunnel("t2", cfg)
	if err != nil || st2.State != StateConnected || st2.IsDropped {
		t.Fatalf("reconnect t2 failed: state=%s dropped=%v err=%v", st2.State, st2.IsDropped, err)
	}
	dropSSH2()
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		gs := app.GetAllStatus()
		if gs.Tunnels["t2"].IsDropped {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	if !app.GetAllStatus().Tunnels["t2"].IsDropped {
		t.Fatal("expected t2 IsDropped=true before reconnect test")
	}

	st2Reconnected, err := app.ConnectTunnel("t2", cfg)
	if err != nil || st2Reconnected.State != StateConnected || st2Reconnected.IsDropped {
		t.Fatalf("expected successful reconnect to clear IsDropped, got state=%s dropped=%v err=%v", st2Reconnected.State, st2Reconnected.IsDropped, err)
	}
}

func TestDropClearedOnReconnectAndKeepaliveRecovery(t *testing.T) {
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOME", t.TempDir())

	h1, p1, dropSSH := startControllableTestSSH(t, "u1", "pw1")
	lp := reserveFreePort(t)

	app := NewApp()
	t.Cleanup(func() {
		app.DisconnectAll()
	})

	cfg := config.AppConfig{
		ActiveID: "t1",
		Tunnels: []config.TunnelConfig{
			{
				ID:         "t1",
				Name:       "AutoRecover",
				ListenAddr: "127.0.0.1",
				ListenPort: lp,
				Protocol:   config.ProtoMixed,
				Hops: []config.HopConfig{
					{ID: "h1", Host: h1, Port: p1, Username: "u1", AuthType: config.AuthPassword, Password: "pw1"},
				},
			},
		},
	}

	st, err := app.ConnectTunnel("t1", cfg)
	if err != nil || st.State != StateConnected || !st.Running || st.IsDropped {
		t.Fatalf("initial connect failed: state=%s running=%v dropped=%v err=%v", st.State, st.Running, st.IsDropped, err)
	}

	// 1. 触发一次异常掉线
	dropSSH()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if app.GetAllStatus().Tunnels["t1"].IsDropped {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	if !app.GetAllStatus().Tunnels["t1"].IsDropped {
		t.Fatal("expected IsDropped=true after drop")
	}

	// 2. 重连成功：清除 IsDropped 且日志含 reconnected 记录
	reconn, err := app.ConnectTunnel("t1", cfg)
	if err != nil || reconn.State != StateConnected || !reconn.Running || reconn.IsDropped {
		t.Fatalf("reconnect failed: state=%s running=%v dropped=%v err=%v", reconn.State, reconn.Running, reconn.IsDropped, err)
	}
	sawReconnected := false
	for _, entry := range reconn.Logs {
		if strings.Contains(entry.Message, "[INFO] Tunnel [AutoRecover] reconnected.") {
			sawReconnected = true
			break
		}
	}
	if !sawReconnected {
		t.Fatalf("expected reconnected log entry, got %+v", reconn.Logs)
	}

	// 3. 模拟旧会话延迟触发 handleUnexpectedDisconnect：不得污染新会话状态
	app.mu.Lock()
	inst := app.instances["t1"]
	app.mu.Unlock()
	inst.mu.Lock()
	curToken := inst.sessionToken
	inst.mu.Unlock()

	app.handleUnexpectedDisconnect(inst, curToken-1, 1, fmt.Errorf("stale EOF"))
	afterStale := app.GetAllStatus().Tunnels["t1"]
	if afterStale.State != StateConnected || afterStale.IsDropped {
		t.Fatalf("stale disconnect corrupted current session: state=%s dropped=%v", afterStale.State, afterStale.IsDropped)
	}

	// 4. 模拟心跳恢复：updateTunnelLatency(rttMs >= 0) 清除残留 isDropped 并记录重连
	inst.mu.Lock()
	inst.isDropped = true
	inst.mu.Unlock()
	app.updateTunnelLatency(inst, curToken, 24)
	afterKA := app.GetAllStatus().Tunnels["t1"]
	if afterKA.State != StateConnected || !afterKA.Running || afterKA.IsDropped || afterKA.LatencyMs != 24 {
		t.Fatalf("expected keepalive recovery to clear IsDropped, got state=%s running=%v dropped=%v latency=%d", afterKA.State, afterKA.Running, afterKA.IsDropped, afterKA.LatencyMs)
	}

	// 5. 异常掉线后手动发起重连但失败时，IsDropped 应保持清除，不回流旧掉线状态
	dropSSH()
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if app.GetAllStatus().Tunnels["t1"].IsDropped {
			break
		}
		time.Sleep(30 * time.Millisecond)
	}
	if !app.GetAllStatus().Tunnels["t1"].IsDropped {
		t.Fatal("expected IsDropped=true after second drop")
	}
	badCfg := cfg
	badCfg.Tunnels[0].Hops = nil
	failedRetry, err := app.ConnectTunnel("t1", badCfg)
	if err == nil || failedRetry.Running || failedRetry.IsDropped {
		t.Fatalf("expected failed manual retry to clear IsDropped, got running=%v dropped=%v err=%v", failedRetry.Running, failedRetry.IsDropped, err)
	}
}

func TestGlobalImportMergeAndOverwriteLifecycle(t *testing.T) {
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("HOME", t.TempDir())

	h1, p1, _ := startControllableTestSSH(t, "u1", "pw1")
	lp1 := reserveFreePort(t)

	app := NewApp()
	t.Cleanup(func() {
		app.DisconnectAll()
	})

	cfg := config.AppConfig{
		Language:    config.LangEN,
		Theme:       config.ThemeDark,
		CloseAction: config.CloseActionTray,
		ActiveID:    "t1",
		SavedHosts: []config.SavedHost{
			{ID: "sh-local", Alias: "LocalNode", Host: h1, Port: p1, User: "u1", AuthType: config.AuthPassword, Password: "local-secret", KeyPath: "/local/.ssh/id_ed25519"},
		},
		Tunnels: []config.TunnelConfig{
			{
				ID:         "t1",
				Name:       "RunningLocal",
				ListenAddr: "127.0.0.1",
				ListenPort: lp1,
				Protocol:   config.ProtoMixed,
				Hops: []config.HopConfig{
					{ID: "h1", SavedHostID: "sh-local", Host: h1, Port: p1, Username: "u1", AuthType: config.AuthPassword, Password: "pw1"},
				},
			},
			{
				ID:         "t2",
				Name:       "DroppedLocal",
				ListenAddr: "127.0.0.1",
				ListenPort: reserveFreePort(t),
				Protocol:   config.ProtoMixed,
				Hops: []config.HopConfig{
					{ID: "h2", Host: h1, Port: p1, Username: "u1", AuthType: config.AuthPassword, Password: "pw1"},
				},
			},
		},
	}

	st1, err := app.ConnectTunnel("t1", cfg)
	if err != nil || st1.State != StateConnected {
		t.Fatalf("ConnectTunnel t1 failed: state=%s err=%v", st1.State, err)
	}

	// 模拟 t2 处于异常掉线状态
	app.mu.Lock()
	inst2 := app.instances["t2"]
	app.mu.Unlock()
	inst2.mu.Lock()
	inst2.state = StateError
	inst2.isDropped = true
	inst2.lastError = "simulated drop"
	inst2.mu.Unlock()

	// 1. 测试“追加合并 (merge)”：保留运行中 t1、保留本地密码、重映射冲突 ID、清空导入密码
	mergeBackupJSON := []byte(`{
  "app": "hopsock",
  "scope": "all",
  "version": 1,
  "exported_at": "2026-12-11T10:00:00Z",
  "saved_hosts": [
    {"id": "sh-local", "alias": "ImportedNode", "host": "10.1.1.1", "port": 2222, "user": "ops", "auth_type": "key", "password": "injected-pw", "key_path": "~/.ssh/id_ed25519"}
  ],
  "tunnels": [
    {"id": "t1", "name": "ImpA", "listenAddr": "127.0.0.1", "listenPort": 10911, "protocol": "mixed", "hops": [{"id": "ih1", "saved_host_id": "sh-local", "host": "10.1.1.1", "port": 2222, "username": "ops", "authType": "key", "password": "injected-pw", "keyPath": "~/.ssh/id_rsa"}]},
    {"id": "t3", "name": "ImpB", "listenAddr": "127.0.0.1", "listenPort": 10912, "protocol": "socks5", "hops": [{"id": "ih2", "saved_host_id": "sh-local", "host": "10.1.1.1", "port": 2222, "username": "ops", "authType": "password"}]}
  ]
}`)
	preview, err := app.prepareImportAllBytes("backup-merge.json", mergeBackupJSON)
	if err != nil || preview.TunnelCount != 2 || preview.SavedHostCount != 1 || preview.Filename != "backup-merge.json" {
		t.Fatalf("prepareImportAllBytes failed: preview=%+v err=%v", preview, err)
	}

	mergedCfg, err := app.ConfirmImportAll("merge")
	if err != nil {
		t.Fatalf("ConfirmImportAll(merge) failed: %v", err)
	}
	if len(mergedCfg.Tunnels) != 4 || len(mergedCfg.SavedHosts) != 2 {
		t.Fatalf("expected 4 tunnels and 2 saved_hosts after merge, got %d / %d", len(mergedCfg.Tunnels), len(mergedCfg.SavedHosts))
	}
	if mergedCfg.SavedHosts[0].Password != "local-secret" || mergedCfg.SavedHosts[0].KeyPath != "/local/.ssh/id_ed25519" || mergedCfg.Tunnels[0].Hops[0].Password != "pw1" {
		t.Fatalf("merge altered local secrets or key_path")
	}
	impHostID := mergedCfg.SavedHosts[1].ID
	if impHostID == "sh-local" || mergedCfg.SavedHosts[1].Password != "" || mergedCfg.SavedHosts[1].KeyPath != "" {
		t.Fatalf("expected remapped host ID and empty password/key_path, got %+v", mergedCfg.SavedHosts[1])
	}
	if mergedCfg.Tunnels[2].Hops[0].SavedHostID != impHostID || mergedCfg.Tunnels[3].Hops[0].SavedHostID != impHostID {
		t.Fatalf("expected imported tunnels linked to remapped host %q, got %q and %q", impHostID, mergedCfg.Tunnels[2].Hops[0].SavedHostID, mergedCfg.Tunnels[3].Hops[0].SavedHostID)
	}
	if mergedCfg.Tunnels[2].Hops[0].Password != "" || mergedCfg.Tunnels[2].Hops[0].KeyPath != "" {
		t.Fatalf("expected imported hop password and key_path cleared")
	}
	gsMerge := app.GetAllStatus()
	if gsMerge.RunningCount != 1 || gsMerge.Tunnels["t1"].State != StateConnected {
		t.Fatalf("expected t1 to remain running after merge, got %+v", gsMerge)
	}

	// 验证磁盘加密持久化可读回
	loadedCfg, _, loadErr := config.Load()
	if loadErr != nil || len(loadedCfg.Tunnels) != 4 || loadedCfg.SavedHosts[0].Password != "local-secret" {
		t.Fatalf("expected encrypted config on disk to round-trip cleanly, len=%d err=%v", len(loadedCfg.Tunnels), loadErr)
	}

	// 2. 测试“覆盖现有 (overwrite)”：先断开运行中隧道释放端口，清除掉线状态，替换全部业务配置
	overwriteBackupJSON := []byte(`{
  "app": "hopsock",
  "scope": "all",
  "version": 1,
  "exported_at": "2026-12-11T10:05:00Z",
  "saved_hosts": [
    {"id": "ow-sh1", "alias": "OWNode", "host": "10.2.2.2", "port": 22, "user": "root", "auth_type": "key", "password": "injected", "key_path": "/tmp/id_ed25519"}
  ],
  "tunnels": [
    {"id": "ow-t1", "name": "OverwriteFirst", "listenAddr": "127.0.0.1", "listenPort": 10920, "protocol": "mixed", "hops": [{"id": "oh1", "saved_host_id": "ow-sh1", "host": "10.2.2.2", "port": 22, "username": "root", "authType": "key", "password": "injected", "keyPath": "/tmp/id_rsa"}]}
  ]
}`)
	if _, err := app.prepareImportAllBytes("backup-ow.json", overwriteBackupJSON); err != nil {
		t.Fatalf("prepareImportAllBytes overwrite failed: %v", err)
	}

	owCfg, err := app.ConfirmImportAll("overwrite")
	if err != nil {
		t.Fatalf("ConfirmImportAll(overwrite) failed: %v", err)
	}
	if len(owCfg.Tunnels) != 1 || owCfg.ActiveID != "ow-t1" || len(owCfg.SavedHosts) != 1 {
		t.Fatalf("unexpected overwrite config: %+v", owCfg)
	}
	if owCfg.Theme != config.ThemeDark || owCfg.Language != config.LangEN || owCfg.CloseAction != config.CloseActionTray {
		t.Fatalf("overwrite lost local preferences: %+v", owCfg)
	}
	if owCfg.SavedHosts[0].Password != "" || owCfg.SavedHosts[0].KeyPath != "" || owCfg.Tunnels[0].Hops[0].Password != "" || owCfg.Tunnels[0].Hops[0].KeyPath != "" {
		t.Fatalf("overwrite did not clear imported passwords and key_path")
	}

	// 验证原运行中隧道 t1 已断开且监听端口 lp1 已释放
	reLn, reErr := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", lp1))
	if reErr != nil {
		t.Fatalf("expected old running tunnel port %d released after overwrite: %v", lp1, reErr)
	}
	_ = reLn.Close()

	gsOW := app.GetAllStatus()
	if gsOW.RunningCount != 0 || gsOW.Tunnels["ow-t1"].IsDropped {
		t.Fatalf("expected RunningCount=0 and no dropped state after overwrite, got %+v", gsOW)
	}

	// 验证底部全局日志为纯英文格式
	var sawMergeLog, sawOverwriteLog bool
	for _, entry := range gsOW.GlobalLogs {
		if strings.Contains(entry.Message, "[INFO] Imported all config (merge): +2 tunnel(s), +1 saved host(s). Passwords and key paths cleared for security.") {
			sawMergeLog = true
		}
		if strings.Contains(entry.Message, "[INFO] Imported all config (overwrite): 1 tunnel(s), 1 saved host(s). Passwords and key paths cleared for security.") {
			sawOverwriteLog = true
		}
	}
	if !sawMergeLog || !sawOverwriteLog {
		t.Fatalf("expected pure English [INFO] import logs, got %+v", gsOW.GlobalLogs)
	}
}

func TestWindowHiddenSuppressesEventEmitWhileRecordingLogs(t *testing.T) {
	a := NewApp()
	a.ctx = context.Background()
	tunCfg := config.TunnelConfig{
		ID:         "t1",
		Name:       "Demo",
		ListenAddr: "127.0.0.1",
		ListenPort: 10808,
		Protocol:   config.ProtoMixed,
	}
	inst := newTunnelInstance(tunCfg)
	a.mu.Lock()
	a.cfg.Tunnels = []config.TunnelConfig{tunCfg}
	a.instances["t1"] = inst
	a.mu.Unlock()

	a.windowHidden.Store(true)
	// When windowHidden is true, runtime.EventsEmit must be skipped (otherwise context.Background() panics)
	// while in-memory tunnel logs continue to be recorded.
	a.appendTunnelLog(inst, "info", "Background heartbeat ok.")
	inst.mu.Lock()
	snap := inst.snapshotLocked()
	inst.mu.Unlock()
	a.emitTunnelStatus(snap)
	a.emitGlobalStatus()

	gs := a.GetAllStatus()
	st, ok := gs.Tunnels["t1"]
	if !ok {
		t.Fatalf("expected t1 in GetAllStatus")
	}
	if len(st.Logs) != 1 || !strings.Contains(st.Logs[0].Message, "Background heartbeat ok.") {
		t.Fatalf("expected log recorded while hidden, got %+v", st.Logs)
	}

	a.windowHidden.Store(false)
	a.ctx = nil
}

func TestResolveHostKeyMismatchAndKnownHostsRPC(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)

	a := NewApp()
	if err := a.ResolveHostKeyMismatch("", "append"); err == nil {
		t.Fatal("expected error for empty token")
	}
	if err := a.ResolveHostKeyMismatch("unknown", "invalid"); err == nil {
		t.Fatal("expected error for invalid mode")
	}

	_, privA, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("gen keyA: %v", err)
	}
	signerA, _ := ssh.NewSignerFromKey(privA)
	_, privB, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("gen keyB: %v", err)
	}
	signerB, _ := ssh.NewSignerFromKey(privB)

	khPath, err := sshchain.KnownHostsPath()
	if err != nil {
		t.Fatalf("KnownHostsPath: %v", err)
	}
	if err := sshchain.AppendKnownHostKey(khPath, "[1.1.1.1]:3122", signerA.PublicKey()); err != nil {
		t.Fatalf("seed known_hosts: %v", err)
	}

	// Register expired token -> must fail
	expiredInfo := a.registerPendingHostKey(&sshchain.HostKeyMismatchError{
		HopIndex:             1,
		Host:                 "1.1.1.1:3122",
		NormalizedHost:       "[1.1.1.1]:3122",
		KeyType:              signerB.PublicKey().Type(),
		GotFingerprint:       ssh.FingerprintSHA256(signerB.PublicKey()),
		ExistingFingerprints: []string{ssh.FingerprintSHA256(signerA.PublicKey())},
		Key:                  signerB.PublicKey(),
		KnownHostsPath:       khPath,
	}, "t1", "Demo")
	a.mu.Lock()
	entry := a.pendingHostKeys[expiredInfo.Token]
	entry.expiresAt = time.Now().Add(-1 * time.Minute)
	a.pendingHostKeys[expiredInfo.Token] = entry
	a.mu.Unlock()
	if err := a.ResolveHostKeyMismatch(expiredInfo.Token, "append"); err == nil {
		t.Fatal("expected expired token to be rejected")
	}

	// Register valid token -> append succeeds, reuse fails
	inst := newTunnelInstance(config.TunnelConfig{ID: "t1", Name: "Demo"})
	info := a.registerPendingHostKey(&sshchain.HostKeyMismatchError{
		HopIndex:             1,
		Host:                 "1.1.1.1:3122",
		NormalizedHost:       "[1.1.1.1]:3122",
		KeyType:              signerB.PublicKey().Type(),
		GotFingerprint:       ssh.FingerprintSHA256(signerB.PublicKey()),
		ExistingFingerprints: []string{ssh.FingerprintSHA256(signerA.PublicKey())},
		Key:                  signerB.PublicKey(),
		KnownHostsPath:       khPath,
	}, "t1", "Demo")
	inst.mu.Lock()
	inst.hostKeyMismatch = info
	inst.mu.Unlock()
	a.mu.Lock()
	a.instances["t1"] = inst
	a.mu.Unlock()

	if err := a.ResolveHostKeyMismatch(info.Token, "append"); err != nil {
		t.Fatalf("ResolveHostKeyMismatch(append) failed: %v", err)
	}
	if err := a.ResolveHostKeyMismatch(info.Token, "append"); err == nil {
		t.Fatal("expected one-time token reuse to fail")
	}

	inst.mu.Lock()
	cleared := inst.hostKeyMismatch == nil
	logs := append([]LogEntry(nil), inst.logs...)
	inst.mu.Unlock()
	if !cleared {
		t.Fatal("expected inst.hostKeyMismatch cleared after resolve")
	}
	if len(logs) == 0 || !strings.Contains(logs[len(logs)-1].Message, "[WARN] Trusted additional SSH host key") {
		t.Fatalf("expected English [WARN] log, got %+v", logs)
	}

	entries, err := a.ListKnownHosts()
	if err != nil {
		t.Fatalf("ListKnownHosts failed: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("expected 2 coexisting known hosts, got %+v", entries)
	}

	if err := a.DeleteKnownHost("[1.1.1.1]:3122", ssh.FingerprintSHA256(signerA.PublicKey())); err != nil {
		t.Fatalf("DeleteKnownHost failed: %v", err)
	}
	entries, err = a.ListKnownHosts()
	if err != nil {
		t.Fatalf("ListKnownHosts after delete failed: %v", err)
	}
	if len(entries) != 1 || entries[0].Fingerprint != ssh.FingerprintSHA256(signerB.PublicKey()) {
		t.Fatalf("expected only signerB left, got %+v", entries)
	}
}
