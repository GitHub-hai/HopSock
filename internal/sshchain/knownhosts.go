package sshchain

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sync"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"hopsock/internal/config"
)

var knownHostsMu sync.Mutex

// HostKeyMismatchError 表示目标 SSH 服务器提供的公钥与本地 ~/.hopsock/known_hosts 中已钉选记录不一致。
type HostKeyMismatchError struct {
	Host           string
	GotFingerprint string
	KnownHostsPath string
}

func (e *HostKeyMismatchError) Error() string {
	return fmt.Sprintf("SSH host key mismatch for %s (got %s); check %s", e.Host, e.GotFingerprint, e.KnownHostsPath)
}

// KnownHostsPath 返回 ~/.hopsock/known_hosts 绝对路径。
func KnownHostsPath() (string, error) {
	dir, err := config.ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "known_hosts"), nil
}

// DefaultTOFUHostKeyCallback 返回基于 ~/.hopsock/known_hosts 的 TOFU（首次信任并钉选）主机密钥校验回调。
func DefaultTOFUHostKeyCallback(onLog func(level, msg string)) ssh.HostKeyCallback {
	path, err := KnownHostsPath()
	if err != nil {
		return func(hostname string, remote net.Addr, key ssh.PublicKey) error {
			return fmt.Errorf("failed to resolve known_hosts path: %w", err)
		}
	}
	return NewTOFUHostKeyCallback(path, onLog)
}

// NewTOFUHostKeyCallback 在指定 known_hosts 文件路径上实现首次信任并钉选（TOFU）及密钥变更拒绝。
func NewTOFUHostKeyCallback(path string, onLog func(level, msg string)) ssh.HostKeyCallback {
	return func(hostname string, remote net.Addr, key ssh.PublicKey) error {
		knownHostsMu.Lock()
		defer knownHostsMu.Unlock()

		fp := ssh.FingerprintSHA256(key)

		if _, statErr := os.Stat(path); statErr == nil {
			cb, err := knownhosts.New(path)
			if err != nil {
				return fmt.Errorf("failed to load known_hosts (%s): %w", path, err)
			}
			err = cb(hostname, remote, key)
			if err == nil {
				return nil
			}
			var keyErr *knownhosts.KeyError
			if !errors.As(err, &keyErr) {
				return err
			}
			if len(keyErr.Want) > 0 {
				if onLog != nil {
					onLog("error", fmt.Sprintf("SSH host key mismatch for %s (got %s); possible MITM attack", hostname, fp))
				}
				return &HostKeyMismatchError{
					Host:           hostname,
					GotFingerprint: fp,
					KnownHostsPath: path,
				}
			}
		} else if !errors.Is(statErr, os.ErrNotExist) {
			return fmt.Errorf("failed to stat known_hosts (%s): %w", path, statErr)
		}

		// 首次连接该主机：创建目录（0700）并追加钉选公钥（0600）
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return fmt.Errorf("failed to create known_hosts dir: %w", err)
		}
		line := knownhosts.Line([]string{knownhosts.Normalize(hostname)}, key)
		f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
		if err != nil {
			return fmt.Errorf("failed to open known_hosts for append: %w", err)
		}
		_, writeErr := f.WriteString(line + "\n")
		closeErr := f.Close()
		if writeErr != nil {
			return fmt.Errorf("failed to write known_hosts: %w", writeErr)
		}
		if closeErr != nil {
			return fmt.Errorf("failed to close known_hosts: %w", closeErr)
		}

		if onLog != nil {
			onLog("info", fmt.Sprintf("Trusted and pinned SSH host key (TOFU) for %s: %s", hostname, fp))
		}
		return nil
	}
}
