package singleinstance

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"hopsock/internal/config"
)

// ErrAlreadyRunning 表示已有另一个 HopSock 实例正在运行。
var ErrAlreadyRunning = errors.New("already running")

// Lock 持有进程级单实例排他文件锁，确保同一台机器仅运行一个 HopSock 实例。
type Lock struct {
	mu   sync.Mutex
	file *os.File
	path string
}

// DefaultLockPath 返回单实例锁文件路径（~/.hopsock/hopsock.lock）。
func DefaultLockPath() (string, error) {
	dir, err := config.ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "hopsock.lock"), nil
}

// Acquire 尝试获取非阻塞排他文件锁；若已有实例持有该锁则返回 ErrAlreadyRunning。
func Acquire(lockPath string) (*Lock, error) {
	if lockPath == "" {
		return nil, errors.New("lock file path cannot be empty")
	}
	if err := os.MkdirAll(filepath.Dir(lockPath), 0o700); err != nil {
		return nil, fmt.Errorf("failed to create lock directory: %w", err)
	}

	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("failed to open lock file: %w", err)
	}

	if err := tryLockFile(f); err != nil {
		_ = f.Close()
		return nil, err
	}

	// 记录当前进程 PID 便于排查（非锁判定依据，忽略写入失败）。
	_ = f.Truncate(0)
	_, _ = f.Seek(0, 0)
	_, _ = fmt.Fprintf(f, "%d\n", os.Getpid())

	return &Lock{
		file: f,
		path: lockPath,
	}, nil
}

// Release 幂等释放单实例排他锁并关闭底层文件句柄（不删除锁文件以避免 POSIX inode 竞态）。
func (l *Lock) Release() error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	f := l.file
	l.file = nil
	l.mu.Unlock()

	if f == nil {
		return nil
	}

	unlockErr := unlockFile(f)
	closeErr := f.Close()
	if unlockErr != nil {
		return unlockErr
	}
	return closeErr
}
