package main

import (
	"context"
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

const taskbarReserveHeight = 48

// computeMaxWindowBounds 根据当前屏幕计算窗口最大尺寸上限（宽度上限 900，高度上限为屏幕高度减去任务栏预留且不低于 650）。
func computeMaxWindowBounds(screens []runtime.Screen) (int, int) {
	if len(screens) == 0 {
		return config.MaxWindowWidth, 900
	}
	chosen := screens[0]
	foundCurrent := false
	for _, s := range screens {
		if s.IsCurrent {
			chosen = s
			foundCurrent = true
			break
		}
	}
	if !foundCurrent {
		for _, s := range screens {
			if s.IsPrimary {
				chosen = s
				break
			}
		}
	}

	sw := chosen.Size.Width
	if sw <= 0 {
		sw = chosen.Width
	}
	sh := chosen.Size.Height
	if sh <= 0 {
		sh = chosen.Height
	}

	w := config.MaxWindowWidth
	if sw > 0 && sw < w {
		w = sw
	}
	if w < config.MinWindowWidth {
		w = config.MinWindowWidth
	}

	h := 900
	if sh > 0 {
		h = sh - taskbarReserveHeight
	}
	if h < config.MinWindowHeight {
		h = config.MinWindowHeight
	}
	return w, h
}

func (a *App) getMaxWindowBounds(ctx context.Context) (int, int) {
	if ctx == nil {
		return computeMaxWindowBounds(nil)
	}
	screens, _ := runtime.ScreenGetAll(ctx)
	return computeMaxWindowBounds(screens)
}

func clampNormalWindowSize(width, height, maxW, maxH int) (int, int) {
	w, h := config.NormalizeWindowSize(width, height)
	if maxW >= config.MinWindowWidth && w > maxW {
		w = maxW
	}
	if maxH >= config.MinWindowHeight && h > maxH {
		h = maxH
	}
	return w, h
}

func (a *App) applyMaximizedLayout(ctx context.Context) {
	if ctx == nil {
		return
	}
	if runtime.WindowIsMaximised(ctx) {
		runtime.WindowUnmaximise(ctx)
	}
	maxW, maxH := a.getMaxWindowBounds(ctx)

	runtime.WindowSetMinSize(ctx, config.MinWindowWidth, config.MinWindowHeight)
	runtime.WindowSetMaxSize(ctx, maxW, maxH)
	runtime.WindowSetSize(ctx, maxW, maxH)
	runtime.WindowCenter(ctx)
	runtime.WindowSetMinSize(ctx, maxW, maxH)
	runtime.WindowSetMaxSize(ctx, maxW, maxH)
	runtime.EventsEmit(ctx, "window:maximized", true)
}

func (a *App) applyNormalLayout(ctx context.Context, normalW, normalH int, center bool) (int, int) {
	if ctx == nil {
		return config.NormalizeWindowSize(normalW, normalH)
	}
	maxW, maxH := a.getMaxWindowBounds(ctx)
	w, h := clampNormalWindowSize(normalW, normalH, maxW, maxH)
	runtime.WindowSetMinSize(ctx, config.MinWindowWidth, config.MinWindowHeight)
	runtime.WindowSetMaxSize(ctx, maxW, maxH)
	runtime.WindowSetSize(ctx, w, h)
	if center {
		runtime.WindowCenter(ctx)
	}
	runtime.EventsEmit(ctx, "window:maximized", false)
	return w, h
}

func (a *App) applyNormalBoundsOnShow(ctx context.Context) {
	if ctx == nil {
		return
	}
	maxW, maxH := a.getMaxWindowBounds(ctx)
	runtime.WindowSetMinSize(ctx, config.MinWindowWidth, config.MinWindowHeight)
	runtime.WindowSetMaxSize(ctx, maxW, maxH)
	curW, curH := runtime.WindowGetSize(ctx)
	if curW > 0 && curH > 0 {
		clampedW, clampedH := clampNormalWindowSize(curW, curH, maxW, maxH)
		if clampedW != curW || clampedH != curH {
			runtime.WindowSetSize(ctx, clampedW, clampedH)
		}
	}
	runtime.EventsEmit(ctx, "window:maximized", false)
}

// ShowMainWindow 从系统托盘或最小化状态唤出并还原主窗口，保留最大化尺寸与前端状态。
func (a *App) ShowMainWindow() {
	if a.ctx == nil || a.isQuitting.Load() {
		return
	}

	a.windowHidden.Store(false)
	a.trimSeq.Add(1)
	runtime.WindowShow(a.ctx)
	runtime.WindowUnminimise(a.ctx)

	a.mu.Lock()
	cfgMax := a.cfg.WindowMaximized
	a.mu.Unlock()
	isMax := a.isMaximized.Load() || cfgMax
	a.isMaximized.Store(isMax)

	if isMax {
		a.applyMaximizedLayout(a.ctx)
	} else {
		a.applyNormalBoundsOnShow(a.ctx)
	}

	runtime.WindowSetAlwaysOnTop(a.ctx, true)
	runtime.WindowSetAlwaysOnTop(a.ctx, false)
	a.emitGlobalStatus()
}

// MinimiseWindow 执行操作系统标准的窗口最小化（保留在任务栏 / 程序坞，不隐藏到托盘）。
func (a *App) MinimiseWindow() {
	if a.ctx == nil || a.isQuitting.Load() {
		return
	}
	runtime.WindowMinimise(a.ctx)
	a.scheduleBackgroundTrim(func() bool {
		return a.ctx != nil && runtime.WindowIsMinimised(a.ctx)
	})
}

// IsWindowMaximised 返回当前窗口是否处于纵向满高最大化状态。
func (a *App) IsWindowMaximised() bool {
	if a.ctx == nil {
		return false
	}
	return a.isMaximized.Load()
}

// ToggleMaximiseWindow 在普通窗口与“宽 900px × 纵向满高”最大化之间切换，并静默持久化窗口状态。
func (a *App) ToggleMaximiseWindow() bool {
	if a.ctx == nil || a.isQuitting.Load() {
		return false
	}
	if a.isMaximized.Load() {
		a.isMaximized.Store(false)
		a.mu.Lock()
		normalW := a.cfg.WindowWidth
		normalH := a.cfg.WindowHeight
		a.mu.Unlock()
		w, h := a.applyNormalLayout(a.ctx, normalW, normalH, true)
		a.updateWindowGeometry(w, h, false, true)
		return false
	}

	curW, curH := runtime.WindowGetSize(a.ctx)
	if curW > 0 && curH > 0 {
		maxW, maxH := a.getMaxWindowBounds(a.ctx)
		normalW, normalH := clampNormalWindowSize(curW, curH, maxW, maxH)
		a.mu.Lock()
		a.cfg.WindowWidth = normalW
		a.cfg.WindowHeight = normalH
		a.mu.Unlock()
	}
	a.isMaximized.Store(true)
	a.updateWindowGeometry(0, 0, true, true)
	a.applyMaximizedLayout(a.ctx)
	return true
}

// SyncWindowState 响应前端防抖 resize 事件：仅在非最大化时持久化普通窗口尺寸（并钳制在合法区间内）。
func (a *App) SyncWindowState() bool {
	if a.ctx == nil || a.isQuitting.Load() || !a.windowReady.Load() {
		return a.isMaximized.Load()
	}
	if runtime.WindowIsMinimised(a.ctx) {
		return a.isMaximized.Load()
	}
	if a.isMaximized.Load() {
		return true
	}

	w, h := runtime.WindowGetSize(a.ctx)
	if w <= 0 || h <= 0 {
		return false
	}
	maxW, maxH := a.getMaxWindowBounds(a.ctx)
	cw, ch := clampNormalWindowSize(w, h, maxW, maxH)
	a.updateWindowGeometry(cw, ch, false, false)
	return false
}

func (a *App) updateWindowGeometry(w, h int, maximized, forceSave bool) {
	a.mu.Lock()
	changed := a.cfg.WindowMaximized != maximized
	a.cfg.WindowMaximized = maximized
	if !maximized && w >= config.MinWindowWidth && h >= config.MinWindowHeight {
		if a.cfg.WindowWidth != w || a.cfg.WindowHeight != h {
			a.cfg.WindowWidth = w
			a.cfg.WindowHeight = h
			changed = true
		}
	} else if maximized && w >= config.MinWindowWidth && h >= config.MinWindowHeight && (a.cfg.WindowWidth <= 0 || a.cfg.WindowHeight <= 0) {
		a.cfg.WindowWidth = w
		a.cfg.WindowHeight = h
		changed = true
	}
	hasLoaded := a.configPath != ""
	cfgCopy := a.cfg.Clone()
	a.mu.Unlock()

	if (changed || forceSave) && hasLoaded {
		cfgCopy.Normalize()
		_ = config.Save(cfgCopy)
	}
}

// HideToTray 将主窗口无感隐藏至系统托盘，保持后台 SSH 隧道运行。
func (a *App) HideToTray() {
	if a.ctx == nil || a.isQuitting.Load() {
		return
	}
	a.windowHidden.Store(true)
	runtime.WindowHide(a.ctx)
	a.scheduleBackgroundTrim(func() bool {
		return a.windowHidden.Load()
	})
}

func (a *App) scheduleBackgroundTrim(stillInactive func() bool) {
	seq := a.trimSeq.Add(1)
	go func() {
		for _, wait := range []time.Duration{150 * time.Millisecond, 1850 * time.Millisecond} {
			time.Sleep(wait)
			if a.trimSeq.Load() != seq || a.isQuitting.Load() || !stillInactive() {
				return
			}
			trimBackgroundMemory()
		}
	}()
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
