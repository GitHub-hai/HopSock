package main

import (
	"time"

	"github.com/energye/systray"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"hopsock/internal/config"
)

func trayLocaleStrings(lang string) (tooltip, showTitle, showTip, discTitle, discTip, quitTitle, quitTip string) {
	if config.NormalizeLanguage(lang) == config.LangEN {
		return "HopSock - Multi-Hop SSH Proxy",
			"Show Main Window",
			"Show and restore the HopSock window",
			"Disconnect All Tunnels",
			"Safely disconnect all running SSH tunnels",
			"Quit HopSock",
			"Disconnect all tunnels and exit HopSock"
	}
	return "HopSock - 多级 SSH 代理",
		"显示主窗口",
		"显示并还原 HopSock 主窗口",
		"断开全部隧道",
		"一键安全断开当前所有运行中的 SSH 隧道",
		"退出 HopSock",
		"断开所有隧道并彻底退出 HopSock"
}

func (a *App) currentLanguage() string {
	a.mu.Lock()
	lang := a.cfg.Language
	a.mu.Unlock()
	return config.NormalizeLanguage(lang)
}

func (a *App) onTrayReady() {
	tooltip, showTitle, showTip, discTitle, discTip, quitTitle, quitTip := trayLocaleStrings(a.currentLanguage())

	systray.SetIcon(trayIcon)
	systray.SetTooltip(tooltip)

	mShow := systray.AddMenuItem(showTitle, showTip)
	mShow.Click(func() {
		a.ShowMainWindow()
	})

	mDisconnectAll := systray.AddMenuItem(discTitle, discTip)
	mDisconnectAll.Click(func() {
		go a.DisconnectAll()
	})

	systray.AddSeparator()

	mQuit := systray.AddMenuItem(quitTitle, quitTip)
	mQuit.Click(func() {
		go a.QuitApp()
	})

	a.mu.Lock()
	a.trayShowItem = mShow
	a.trayDiscItem = mDisconnectAll
	a.trayQuitItem = mQuit
	a.mu.Unlock()

	a.configureTrayPlatform()
}

func (a *App) updateTrayLanguage(lang string) {
	if !a.trayStarted.Load() {
		return
	}
	a.mu.Lock()
	mShow := a.trayShowItem
	mDisc := a.trayDiscItem
	mQuit := a.trayQuitItem
	a.mu.Unlock()

	tooltip, showTitle, showTip, discTitle, discTip, quitTitle, quitTip := trayLocaleStrings(lang)
	systray.SetTooltip(tooltip)
	if mShow != nil {
		mShow.SetTitle(showTitle)
		mShow.SetTooltip(showTip)
	}
	if mDisc != nil {
		mDisc.SetTitle(discTitle)
		mDisc.SetTooltip(discTip)
	}
	if mQuit != nil {
		mQuit.SetTitle(quitTitle)
		mQuit.SetTooltip(quitTip)
	}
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
