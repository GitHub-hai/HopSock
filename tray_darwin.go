//go:build darwin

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
		start()
	})
}

func (a *App) stopTray() {
	if !a.trayStarted.Load() {
		return
	}
	a.trayEndOnce.Do(func() {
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
	// macOS 下显式绑定 NSMenu 至 NSStatusItem，点击状态栏图标即可弹出菜单。
	systray.CreateMenu()
}
