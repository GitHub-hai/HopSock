//go:build windows

package singleinstance

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32DLL       = windows.NewLazySystemDLL("user32.dll")
	procMessageBoxW = user32DLL.NewProc("MessageBoxW")
)

const (
	mbOK            = 0x00000000
	mbIconError     = 0x00000010
	mbSetForeground = 0x00010000
	mbTopmost       = 0x00040000
)

// ShowErrorAlert 弹出 Windows 原生错误提示框，确保中文文案与置顶显示正常。
func ShowErrorAlert(title, message string) {
	titlePtr, err1 := windows.UTF16PtrFromString(title)
	msgPtr, err2 := windows.UTF16PtrFromString(message)
	if err1 != nil || err2 != nil {
		_, _ = os.Stderr.WriteString(title + ": " + message + "\n")
		return
	}
	_, _, _ = procMessageBoxW.Call(
		0,
		uintptr(unsafe.Pointer(msgPtr)),
		uintptr(unsafe.Pointer(titlePtr)),
		uintptr(mbOK|mbIconError|mbSetForeground|mbTopmost),
	)
}
