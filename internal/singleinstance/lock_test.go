package singleinstance

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestAcquireAndReleaseSingleInstanceLock(t *testing.T) {
	lockPath := filepath.Join(t.TempDir(), ".hopsock", "hopsock.lock")

	lock1, err := Acquire(lockPath)
	if err != nil {
		t.Fatalf("first Acquire failed: %v", err)
	}

	// 持有期间再次获取应返回 ErrAlreadyRunning
	lock2, err := Acquire(lockPath)
	if !errors.Is(err, ErrAlreadyRunning) || lock2 != nil {
		t.Fatalf("expected ErrAlreadyRunning on second Acquire, got lock=%v err=%v", lock2, err)
	}

	// 幂等释放锁
	if err := lock1.Release(); err != nil {
		t.Fatalf("Release failed: %v", err)
	}
	if err := lock1.Release(); err != nil {
		t.Fatalf("second Release should be idempotent, got: %v", err)
	}

	// 释放后应可重新获取锁
	lock3, err := Acquire(lockPath)
	if err != nil {
		t.Fatalf("Acquire after Release failed: %v", err)
	}
	if err := lock3.Release(); err != nil {
		t.Fatalf("lock3 Release failed: %v", err)
	}
}
