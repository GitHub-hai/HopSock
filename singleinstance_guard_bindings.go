//go:build bindings

package main

import (
	"hopsock/internal/config"
	"hopsock/internal/singleinstance"
)

// wails build 生成绑定时会以 -tags bindings 运行临时程序，此处跳过单实例锁以免被运行中的实例弹窗阻塞。
func acquireSingleInstanceOrExit() *singleinstance.Lock {
	return nil
}

func peekInitialWindowSize() (int, int) {
	return config.DefaultWindowWidth, config.DefaultWindowHeight
}
