package sshchain

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"hopsock/internal/config"
)

var knownHostsMu sync.Mutex

// HostKeyMismatchError 表示目标 SSH 服务器提供的公钥与本地 ~/.hopsock/known_hosts 中已钉选记录不一致。
type HostKeyMismatchError struct {
	HopIndex             int
	Host                 string
	NormalizedHost       string
	KeyType              string
	GotFingerprint       string
	ExistingFingerprints []string
	Key                  ssh.PublicKey
	KnownHostsPath       string
}

// KnownHostEntry 描述一条解析自 ~/.hopsock/known_hosts 的已知主机指纹记录。
type KnownHostEntry struct {
	Host        string `json:"host"`
	KeyType     string `json:"key_type"`
	Fingerprint string `json:"fingerprint"`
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
				existing := make([]string, 0, len(keyErr.Want))
				seenFP := make(map[string]struct{}, len(keyErr.Want))
				for _, w := range keyErr.Want {
					if w.Key == nil {
						continue
					}
					wfp := ssh.FingerprintSHA256(w.Key)
					if _, dup := seenFP[wfp]; dup {
						continue
					}
					seenFP[wfp] = struct{}{}
					existing = append(existing, wfp)
				}
				if onLog != nil {
					onLog("error", fmt.Sprintf("SSH host key mismatch for %s (got %s); possible MITM attack", hostname, fp))
				}
				return &HostKeyMismatchError{
					Host:                 hostname,
					NormalizedHost:       normalizeHostPattern(hostname),
					KeyType:              key.Type(),
					GotFingerprint:       fp,
					ExistingFingerprints: existing,
					Key:                  key,
					KnownHostsPath:       path,
				}
			}
		} else if !errors.Is(statErr, os.ErrNotExist) {
			return fmt.Errorf("failed to stat known_hosts (%s): %w", path, statErr)
		}

		// 首次连接该主机：创建目录（0700）并追加钉选公钥（0600）
		line := knownhosts.Line([]string{normalizeHostPattern(hostname)}, key)
		if err := appendKnownHostLineLocked(path, line); err != nil {
			return err
		}

		if onLog != nil {
			onLog("info", fmt.Sprintf("Trusted and pinned SSH host key (TOFU) for %s: %s", hostname, fp))
		}
		return nil
	}
}

func normalizeHostPattern(addr string) string {
	s := strings.TrimSpace(addr)
	if s == "" {
		return ""
	}
	if strings.HasPrefix(s, "[") {
		if _, _, err := net.SplitHostPort(s); err != nil {
			return s
		}
	}
	return knownhosts.Normalize(s)
}

func appendKnownHostLineLocked(path, line string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("failed to create known_hosts dir: %w", err)
	}

	prefix := ""
	if info, err := os.Stat(path); err == nil && info.Size() > 0 {
		rf, openErr := os.Open(path)
		if openErr != nil {
			return fmt.Errorf("failed to inspect known_hosts tail: %w", openErr)
		}
		var lastByte [1]byte
		_, seekErr := rf.Seek(-1, 2)
		var readErr error
		if seekErr == nil {
			_, readErr = rf.Read(lastByte[:])
		}
		_ = rf.Close()
		if seekErr == nil && readErr == nil && lastByte[0] != '\n' {
			prefix = "\n"
		}
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return fmt.Errorf("failed to open known_hosts for append: %w", err)
	}
	_, writeErr := f.WriteString(prefix + line + "\n")
	closeErr := f.Close()
	if writeErr != nil {
		return fmt.Errorf("failed to write known_hosts: %w", writeErr)
	}
	if closeErr != nil {
		return fmt.Errorf("failed to close known_hosts: %w", closeErr)
	}
	return nil
}

func writeFileAtomic0600(path string, content []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("failed to create known_hosts dir: %w", err)
	}
	tmp, err := os.CreateTemp(dir, ".known_hosts.tmp-*")
	if err != nil {
		return fmt.Errorf("failed to create temp known_hosts: %w", err)
	}
	tmpName := tmp.Name()
	cleanup := func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}
	if err := tmp.Chmod(0o600); err != nil {
		cleanup()
		return fmt.Errorf("failed to chmod temp known_hosts: %w", err)
	}
	if _, err := tmp.Write(content); err != nil {
		cleanup()
		return fmt.Errorf("failed to write temp known_hosts: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return fmt.Errorf("failed to sync temp known_hosts: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("failed to close temp known_hosts: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("failed to replace known_hosts: %w", err)
	}
	return nil
}

func formatKnownHostsLine(hosts []string, key ssh.PublicKey, comment string) string {
	auth := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(key)))
	line := strings.Join(hosts, ",") + " " + auth
	if comment != "" {
		line += " " + comment
	}
	return line
}

func hostMatchesPattern(entryHost, rawTarget, normTarget string) bool {
	if entryHost == rawTarget || entryHost == normTarget {
		return true
	}
	return normalizeHostPattern(entryHost) == normTarget
}

func validateHostPattern(norm string) error {
	if norm == "" {
		return errors.New("host is required")
	}
	if strings.ContainsAny(norm, " \t\r\n,") {
		return errors.New("invalid characters in host pattern")
	}
	return nil
}

// AppendKnownHostKey 为同一 host:port 追加信任一条新的主机公钥（与已有指纹共存，幂等去重）。
func AppendKnownHostKey(path, host string, key ssh.PublicKey) error {
	if key == nil {
		return errors.New("public key is required")
	}
	norm := normalizeHostPattern(host)
	if err := validateHostPattern(norm); err != nil {
		return err
	}
	fp := ssh.FingerprintSHA256(key)

	knownHostsMu.Lock()
	defer knownHostsMu.Unlock()

	if data, err := os.ReadFile(path); err == nil {
		for _, rawLine := range bytes.Split(data, []byte("\n")) {
			trimmed := bytes.TrimSpace(rawLine)
			if len(trimmed) == 0 || trimmed[0] == '#' {
				continue
			}
			marker, hosts, pubKey, _, _, parseErr := ssh.ParseKnownHosts(trimmed)
			if parseErr != nil || marker != "" || pubKey == nil {
				continue
			}
			if ssh.FingerprintSHA256(pubKey) != fp {
				continue
			}
			for _, h := range hosts {
				if hostMatchesPattern(h, host, norm) {
					return nil
				}
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("failed to read known_hosts (%s): %w", path, err)
	}

	line := knownhosts.Line([]string{norm}, key)
	return appendKnownHostLineLocked(path, line)
}

// ReplaceKnownHostKey 移除指定 host:port 的旧指纹记录并写入新公钥（原子替换）。
func ReplaceKnownHostKey(path, host string, key ssh.PublicKey) error {
	if key == nil {
		return errors.New("public key is required")
	}
	norm := normalizeHostPattern(host)
	if err := validateHostPattern(norm); err != nil {
		return err
	}

	knownHostsMu.Lock()
	defer knownHostsMu.Unlock()

	var outLines []string
	data, err := os.ReadFile(path)
	if err == nil {
		rawLines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
		for idx, rawLine := range rawLines {
			if idx == len(rawLines)-1 && rawLine == "" {
				continue
			}
			trimmed := strings.TrimSpace(rawLine)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				outLines = append(outLines, rawLine)
				continue
			}
			marker, hosts, pubKey, comment, _, parseErr := ssh.ParseKnownHosts([]byte(trimmed))
			if parseErr != nil || marker != "" || pubKey == nil {
				outLines = append(outLines, rawLine)
				continue
			}
			remaining := make([]string, 0, len(hosts))
			for _, h := range hosts {
				if !hostMatchesPattern(h, host, norm) {
					remaining = append(remaining, h)
				}
			}
			if len(remaining) == 0 {
				continue
			}
			if len(remaining) == len(hosts) {
				outLines = append(outLines, rawLine)
				continue
			}
			outLines = append(outLines, formatKnownHostsLine(remaining, pubKey, comment))
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("failed to read known_hosts (%s): %w", path, err)
	}

	outLines = append(outLines, knownhosts.Line([]string{norm}, key))
	content := strings.Join(outLines, "\n") + "\n"
	return writeFileAtomic0600(path, []byte(content))
}

// ListKnownHosts 解析并返回 known_hosts 中的全部主机指纹条目。
func ListKnownHosts(path string) ([]KnownHostEntry, error) {
	knownHostsMu.Lock()
	defer knownHostsMu.Unlock()

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []KnownHostEntry{}, nil
		}
		return nil, fmt.Errorf("failed to read known_hosts (%s): %w", path, err)
	}

	entries := make([]KnownHostEntry, 0)
	seen := make(map[string]struct{})
	for _, rawLine := range bytes.Split(data, []byte("\n")) {
		trimmed := bytes.TrimSpace(rawLine)
		if len(trimmed) == 0 || trimmed[0] == '#' {
			continue
		}
		marker, hosts, pubKey, _, _, parseErr := ssh.ParseKnownHosts(trimmed)
		if parseErr != nil || marker != "" || pubKey == nil {
			continue
		}
		fp := ssh.FingerprintSHA256(pubKey)
		kt := pubKey.Type()
		for _, h := range hosts {
			key := h + "\x00" + fp
			if _, dup := seen[key]; dup {
				continue
			}
			seen[key] = struct{}{}
			entries = append(entries, KnownHostEntry{
				Host:        h,
				KeyType:     kt,
				Fingerprint: fp,
			})
		}
	}
	return entries, nil
}

// RemoveKnownHostKey 从 known_hosts 中删除指定 host（以及可选 fingerprint）的指纹记录。
func RemoveKnownHostKey(path, host, fingerprint string) error {
	rawHost := strings.TrimSpace(host)
	norm := normalizeHostPattern(rawHost)
	if norm == "" {
		return errors.New("host is required")
	}
	fpFilter := strings.TrimSpace(fingerprint)

	knownHostsMu.Lock()
	defer knownHostsMu.Unlock()

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("failed to read known_hosts (%s): %w", path, err)
	}

	var outLines []string
	rawLines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	for idx, rawLine := range rawLines {
		if idx == len(rawLines)-1 && rawLine == "" {
			continue
		}
		trimmed := strings.TrimSpace(rawLine)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			outLines = append(outLines, rawLine)
			continue
		}
		marker, hosts, pubKey, comment, _, parseErr := ssh.ParseKnownHosts([]byte(trimmed))
		if parseErr != nil || marker != "" || pubKey == nil {
			outLines = append(outLines, rawLine)
			continue
		}
		if fpFilter != "" && ssh.FingerprintSHA256(pubKey) != fpFilter {
			outLines = append(outLines, rawLine)
			continue
		}
		remaining := make([]string, 0, len(hosts))
		for _, h := range hosts {
			if !hostMatchesPattern(h, rawHost, norm) {
				remaining = append(remaining, h)
			}
		}
		if len(remaining) == 0 {
			continue
		}
		if len(remaining) == len(hosts) {
			outLines = append(outLines, rawLine)
			continue
		}
		outLines = append(outLines, formatKnownHostsLine(remaining, pubKey, comment))
	}

	content := ""
	if len(outLines) > 0 {
		content = strings.Join(outLines, "\n") + "\n"
	}
	return writeFileAtomic0600(path, []byte(content))
}
