//go:build !unix || solaris || aix

package utils

import "time"

// withCacheFileLock runs fn directly on platforms without flock support.
func withCacheFileLock(_ string, _ time.Duration, fn func()) {
	fn()
}
