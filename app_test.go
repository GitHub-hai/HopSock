package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"net"
	"runtime"
	"strconv"
	"strings"
	"testing"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/crypto/ssh"

	"hopsock/internal/config"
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
	if err == nil || !strings.Contains(err.Error(), "占用") || st3.State != StateError {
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
	if err != nil || failRes == nil || failRes.Success || !strings.Contains(failRes.ErrorMsg, "认证失败") {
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
