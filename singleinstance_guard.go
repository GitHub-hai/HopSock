//go:build !bindings

package main

import (
	"errors"
	"os"

	"hopsock/internal/config"
	"hopsock/internal/singleinstance"
)

func peekInitialWindowSize() (int, int) {
	w, h, _ := config.PeekWindowState()
	return w, h
}

func acquireSingleInstanceOrExit() *singleinstance.Lock {
	lockPath, err := singleinstance.DefaultLockPath()
	if err != nil {
		return nil
	}
	instLock, lockErr := singleinstance.Acquire(lockPath)
	if lockErr != nil {
		if errors.Is(lockErr, singleinstance.ErrAlreadyRunning) {
			singleinstance.ShowErrorAlert("HopSock", "HopSock 已在运行中，请勿重复打开（可前往系统托盘查看）。")
			os.Exit(1)
		}
		return nil
	}
	return instLock
}
