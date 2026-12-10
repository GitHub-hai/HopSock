//go:build darwin

package singleinstance

import (
	"os"
	"os/exec"
)

// ShowErrorAlert 弹出 macOS 原生错误提示框，失败时回退至标准错误输出。
func ShowErrorAlert(title, message string) {
	script := `on run argv
display alert (item 1 of argv) message (item 2 of argv) as critical buttons {"确定"} default button 1
end run`
	cmd := exec.Command("osascript", "-e", script, "--", title, message)
	if err := cmd.Run(); err != nil {
		_, _ = os.Stderr.WriteString(title + ": " + message + "\n")
	}
}
