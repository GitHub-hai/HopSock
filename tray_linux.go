//go:build linux || freebsd || openbsd || netbsd

package main

import (
	_ "embed"

	"github.com/energye/systray"
)

//go:embed build/appicon.png
var trayIcon []byte

func (a *App) startTray() {
	a.trayStartOnce.Do(func() {
		a.trayStarted.Store(true)
		start, end := systray.RunWithExternalLoop(a.onTrayReady, a.onTrayExit)
		a.mu.Lock()
		a.trayEnd = end
		a.mu.Unlock()
		go start()
	})
}

func (a *App) stopTray() {
	if !a.trayStarted.Load() {
		return
	}
	a.trayEndOnce.Do(func() {
		defer func() {
			_ = recover()
		}()
		a.mu.Lock()
		end := a.trayEnd
		a.mu.Unlock()
		if end != nil {
			end()
		} else {
			systray.Quit()
		}
	})
}

func (a *App) configureTrayPlatform() {
	// Linux StatusNotifierItem / DBusMenu 原生处理托盘菜单展示。
}
