//go:build windows

package main

import (
	_ "embed"
	goruntime "runtime"

	"github.com/energye/systray"
)

//go:embed build/windows/icon.ico
var trayIcon []byte

func (a *App) startTray() {
	a.trayStartOnce.Do(func() {
		a.trayStarted.Store(true)
		// Windows 下 Win32 消息循环要求创建窗口与 GetMessage 位于同一 OS 线程。
		go func() {
			goruntime.LockOSThread()
			defer goruntime.UnlockOSThread()
			systray.Run(a.onTrayReady, a.onTrayExit)
		}()
	})
}

func (a *App) stopTray() {
	if !a.trayStarted.Load() {
		return
	}
	a.trayEndOnce.Do(func() {
		systray.Quit()
	})
}

func (a *App) configureTrayPlatform() {
	systray.SetOnClick(func(menu systray.IMenu) {
		a.ShowMainWindow()
	})
	systray.SetOnRClick(func(menu systray.IMenu) {
		_ = menu.ShowMenu()
	})
}
