package main

import (
	"time"

	"github.com/energye/systray"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"hopsock/internal/config"
)

const trayTooltip = "HopSock - 多级 SSH 代理"

func (a *App) onTrayReady() {
	systray.SetIcon(trayIcon)
	systray.SetTooltip(trayTooltip)

	mShow := systray.AddMenuItem("显示主窗口", "显示并还原 HopSock 主窗口")
	mShow.Click(func() {
		a.ShowMainWindow()
	})

	mDisconnectAll := systray.AddMenuItem("断开全部隧道", "一键安全断开当前所有运行中的 SSH 隧道")
	mDisconnectAll.Click(func() {
		go a.DisconnectAll()
	})

	systray.AddSeparator()

	mQuit := systray.AddMenuItem("退出 HopSock", "断开所有隧道并彻底退出 HopSock")
	mQuit.Click(func() {
		go a.QuitApp()
	})

	a.configureTrayPlatform()
}

func (a *App) onTrayExit() {
	// 退出清理统一在 cleanupBeforeExit 中幂等执行，避免与 runtime.Quit 循环触发。
}

// ShowMainWindow 从系统托盘或最小化状态唤出并还原主窗口。
func (a *App) ShowMainWindow() {
	if a.ctx == nil || a.isQuitting.Load() {
		return
	}

	// 短暂抑制前端 resize/visibilitychange 回调，避免刚唤出窗口又被误判为最小化。
	a.mu.Lock()
	a.restoringUntil = time.Now().Add(600 * time.Millisecond)
	a.mu.Unlock()

	runtime.WindowShow(a.ctx)
	runtime.WindowUnminimise(a.ctx)
	runtime.WindowSetAlwaysOnTop(a.ctx, true)
	runtime.WindowSetAlwaysOnTop(a.ctx, false)
}

// HideToTray 将主窗口无感隐藏至系统托盘，保持后台 SSH 隧道运行。
func (a *App) HideToTray() {
	if a.ctx == nil || a.isQuitting.Load() {
		return
	}
	runtime.WindowHide(a.ctx)
}

// HideIfMinimised 在系统原生最小化发生时隐藏任务栏窗口并挂入托盘。
func (a *App) HideIfMinimised() {
	if a.ctx == nil || a.isQuitting.Load() {
		return
	}

	a.mu.Lock()
	restoring := time.Now().Before(a.restoringUntil)
	a.mu.Unlock()
	if restoring {
		return
	}

	if runtime.WindowIsMinimised(a.ctx) {
		runtime.WindowHide(a.ctx)
	}
}

// QuitApp 断开所有活跃隧道、保存配置并彻底退出 HopSock。
func (a *App) QuitApp() {
	a.quitOnce.Do(func() {
		a.isQuitting.Store(true)
		a.cleanupBeforeExit()
		if a.ctx != nil {
			runtime.Quit(a.ctx)
		}
	})
}

func (a *App) cleanupBeforeExit() {
	a.cleanupOnce.Do(func() {
		a.DisconnectAll()
		a.saveCurrentConfig()
		a.stopTray()
	})
}

func (a *App) saveCurrentConfig() {
	a.mu.Lock()
	hasLoaded := a.configPath != ""
	cfg := a.cfg.Clone()
	a.mu.Unlock()

	if !hasLoaded {
		return
	}

	cfg.Normalize()
	_ = config.Save(cfg)
}
