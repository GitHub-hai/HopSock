//go:build linux || freebsd || openbsd || netbsd

package singleinstance

import (
	"os"
	"os/exec"
)

// ShowErrorAlert 尝试调用桌面原生弹窗工具提示错误，不可用时回退至标准错误输出。
func ShowErrorAlert(title, message string) {
	candidates := []struct {
		bin  string
		args []string
	}{
		{"zenity", []string{"--error", "--title=" + title, "--text=" + message}},
		{"kdialog", []string{"--title", title, "--error", message}},
		{"xmessage", []string{"-center", "-buttons", "OK:0", title + ": " + message}},
	}
	for _, c := range candidates {
		if path, err := exec.LookPath(c.bin); err == nil {
			if exec.Command(path, c.args...).Run() == nil {
				return
			}
		}
	}
	_, _ = os.Stderr.WriteString(title + ": " + message + "\n")
}
