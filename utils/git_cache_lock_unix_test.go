//go:build unix && !solaris && !aix

package utils

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestWithCacheFileLock_TimeoutSkipsWrite(t *testing.T) {
	cachePath := filepath.Join(t.TempDir(), "repo.json")
	lockPath := cachePath + ".lock"
	lockFile, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		t.Fatalf("failed to open lock file: %v", err)
	}
	defer func() {
		_ = lockFile.Close()
	}()

	fd := int(lockFile.Fd())
	if err := syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatalf("failed to acquire initial flock: %v", err)
	}

	calledWhileLocked := false
	withCacheFileLock(cachePath, 10*time.Millisecond, func() {
		calledWhileLocked = true
	})
	if calledWhileLocked {
		t.Errorf("expected withCacheFileLock to skip fn when lock is held past timeout")
	}

	if err := syscall.Flock(fd, syscall.LOCK_UN); err != nil {
		t.Fatalf("failed to release flock: %v", err)
	}

	calledAfterUnlock := false
	withCacheFileLock(cachePath, 50*time.Millisecond, func() {
		calledAfterUnlock = true
	})
	if !calledAfterUnlock {
		t.Errorf("expected withCacheFileLock to execute fn after lock is released")
	}
}
