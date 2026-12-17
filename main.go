package main

import (
	"embed"
	"runtime/debug"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"hopsock/internal/config"
)

// Version 与 RepoURL 通过编译期 -ldflags "-X main.Version=... -X main.RepoURL=..." 注入。
var (
	Version = "dev"
	RepoURL = "https://github.com/GitHub-hai/HopSock"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	debug.SetGCPercent(50)
	if instLock := acquireSingleInstanceOrExit(); instLock != nil {
		defer func() {
			_ = instLock.Release()
		}()
		app := NewApp()
		app.SetInstanceLockRelease(func() {
			_ = instLock.Release()
		})
		runApp(app)
		return
	}

	app := NewApp()
	runApp(app)
}

func runApp(app *App) {
	initW, initH := peekInitialWindowSize()

	err := wails.Run(&options.App{
		Title:            "HopSock",
		Width:            initW,
		Height:           initH,
		MinWidth:         config.MinWindowWidth,
		MinHeight:        config.MinWindowHeight,
		MaxWidth:         config.MaxWindowWidth,
		Frameless:        true,
		BackgroundColour: &options.RGBA{R: 9, G: 13, B: 22, A: 255},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup:     app.startup,
		OnDomReady:    app.domReady,
		OnBeforeClose: app.beforeClose,
		OnShutdown:    app.shutdown,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			Theme:                windows.SystemDefault,
			WebviewGpuIsDisabled: true,
			CustomTheme: &windows.ThemeSettings{
				DarkModeTitleBar:   windows.RGB(9, 13, 22),
				DarkModeTitleText:  windows.RGB(248, 250, 252),
				DarkModeBorder:     windows.RGB(30, 41, 59),
				LightModeTitleBar:  windows.RGB(248, 250, 252),
				LightModeTitleText: windows.RGB(30, 41, 59),
				LightModeBorder:    windows.RGB(203, 213, 225),
			},
		},
		Mac: &mac.Options{
			TitleBar:   mac.TitleBarHiddenInset(),
			Appearance: mac.DefaultAppearance,
		},
	})
	if err != nil {
		println("HopSock startup failed:", err.Error())
	}
}
