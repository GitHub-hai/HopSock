package main

import (
	"embed"
	"errors"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"hopsock/internal/singleinstance"
)

// Version 与 RepoURL 通过编译期 -ldflags "-X main.Version=... -X main.RepoURL=..." 注入。
var (
	Version = "dev"
	RepoURL = "https://github.com/GitHub-hai/HopSock"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if lockPath, err := singleinstance.DefaultLockPath(); err == nil {
		instLock, lockErr := singleinstance.Acquire(lockPath)
		if lockErr != nil {
			if errors.Is(lockErr, singleinstance.ErrAlreadyRunning) {
				singleinstance.ShowErrorAlert("HopSock", "HopSock 已在运行中，请勿重复打开（可前往系统托盘查看）。")
				os.Exit(1)
			}
		} else {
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
	}

	app := NewApp()
	runApp(app)
}

func runApp(app *App) {

	err := wails.Run(&options.App{
		Title:            "HopSock",
		Width:            380,
		Height:           650,
		MinWidth:         360,
		MinHeight:        580,
		Frameless:        true,
		BackgroundColour: &options.RGBA{R: 9, G: 13, B: 22, A: 255},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup:     app.startup,
		OnBeforeClose: app.beforeClose,
		OnShutdown:    app.shutdown,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			Theme: windows.SystemDefault,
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
		println("HopSock 启动失败:", err.Error())
	}
}
