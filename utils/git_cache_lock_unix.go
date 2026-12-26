//go:build unix && !solaris && !aix

package utils

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const cacheLockInterval = 200 * time.Microsecond

// withCacheFileLock executes fn while holding an exclusive best-effort flock on
// cachePath+".lock". If the lock cannot be created or acquired within timeout,
// fn is skipped so disk writes fail gracefully without blocking the CLI.
func withCacheFileLock(cachePath string, timeout time.Duration, fn func()) {
	if timeout <= 0 {
		timeout = defaultCacheLockTimeout
	}

	dir := filepath.Dir(cachePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return
	}

	lockPath := cachePath + ".lock"
	lockFile, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return
	}
	defer func() {
		_ = lockFile.Close()
	}()

	fd := int(lockFile.Fd())
	deadline := time.Now().Add(timeout)
	for {
		err = syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			defer func() {
				_ = syscall.Flock(fd, syscall.LOCK_UN)
			}()
			fn()
			return
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) && !errors.Is(err, syscall.EAGAIN) && !errors.Is(err, syscall.EINTR) {
			return
		}
		if time.Now().After(deadline) {
			return
		}
		time.Sleep(cacheLockInterval)
	}
}
