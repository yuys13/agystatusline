//go:build !unix

package utils

// withCacheFileLock runs fn directly on platforms without flock support.
func withCacheFileLock(_ string, fn func()) {
	fn()
}
