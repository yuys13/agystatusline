package utils

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func FuzzGitCacheStateMachine(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9})
	f.Add([]byte{0, 5, 1, 2, 6, 10, 11, 2, 3, 8})
	f.Add([]byte{9, 0, 2, 7, 1, 4, 5, 8, 2, 3})

	f.Fuzz(func(t *testing.T, ops []byte) {
		baseDir := t.TempDir()
		cacheRoot := filepath.Join(baseDir, "cache")
		parentDir := filepath.Join(baseDir, "parent")
		subDir := filepath.Join(parentDir, "sub")
		if err := os.MkdirAll(subDir, 0755); err != nil {
			t.Fatalf("failed to create subDir: %v", err)
		}

		// Start with a valid git repo in parentDir.
		gitDir := filepath.Join(parentDir, ".git")
		headPath := filepath.Join(gitDir, "HEAD")
		indexPath := filepath.Join(gitDir, "index")
		initRepo := func(mtime time.Time) {
			_ = os.MkdirAll(gitDir, 0755)
			_ = os.WriteFile(headPath, []byte("ref: refs/heads/main\n"), 0644)
			_ = os.WriteFile(indexPath, []byte("idx"), 0644)
			_ = os.Chtimes(headPath, mtime, mtime)
			_ = os.Chtimes(indexPath, mtime, mtime)
		}

		baseTime := time.Unix(1700000000, 0)
		now := baseTime
		clock := func() time.Time { return now }
		mtimeSeq := 0
		bumpMtime := func() time.Time {
			mtimeSeq++
			return baseTime.Add(time.Duration(mtimeSeq) * time.Second)
		}
		initRepo(baseTime)

		procA := newGitCacheStore(cacheRoot, clock)
		procB := newGitCacheStore(cacheRoot, clock)
		procs := []*gitCacheStore{procA, procB}
		dirs := []string{parentDir, subDir}
		cmds := []string{"symbolic-ref --short HEAD", "status --porcelain"}
		ttlSec := 5

		limit := min(len(ops), 40)
		version := 0
		for i := range limit {
			op := ops[i]
			p := procs[int(op)%2]
			dir := dirs[(int(op)/2)%2]
			cmd := cmds[(int(op)/4)%2]
			ctx := RenderContextDummy{CWD: dir, GitCacheTTLSeconds: ttlSec}

			switch int(op) % 12 {
			case 0, 1: // RunGit normal execution (fails outside a git repo, like real git)
				version++
				wantOut := "out-v" + string(rune('0'+(version%10)))
				got, runErr := p.RunGit(cmd, ctx, ttlSec, func([]string, string) (string, error) {
					if _, gitErr := discoverGitDir(dir); gitErr != nil {
						return "", os.ErrNotExist
					}
					return wantOut, nil
				})
				if runErr == nil {
					if cached, hit := p.GetCacheEntry(dir, cmd, ttlSec); !hit || cached != got {
						t.Fatalf("expected immediate cache hit with %q after RunGit, got hit=%v out=%q", got, hit, cached)
					}
				} else if _, gitErr := discoverGitDir(dir); gitErr != nil {
					if cached, hit := p.GetCacheEntry(dir, cmd, ttlSec); !hit || cached != "" {
						t.Fatalf("expected immediate non-git cache hit after RunGit error in %q, got hit=%v out=%q", dir, hit, cached)
					}
				}
			case 2, 3: // GetCacheEntry consistency check
				out, hit := p.GetCacheEntry(dir, cmd, ttlSec)
				if _, gitErr := discoverGitDir(dir); gitErr != nil && hit && out != "" {
					t.Fatalf("non-git dir %q returned non-empty git cache output %q", dir, out)
				}
			case 4: // RunGit with mid-flight HEAD mutation must not poison cache with stale output
				beforeMeta, beforeErr := p.getGitRepoMetadata(dir)
				staleVal := "stale-midflight"
				_, _ = p.RunGit(cmd, ctx, ttlSec, func([]string, string) (string, error) {
					if beforeErr == nil && beforeMeta != nil {
						nextMtime := bumpMtime()
						_ = os.WriteFile(headPath, []byte("ref: refs/heads/mutated\n"), 0644)
						_ = os.Chtimes(headPath, nextMtime, nextMtime)
						return staleVal, nil
					}
					return "", os.ErrNotExist
				})
				if beforeErr == nil && beforeMeta != nil {
					if cached, hit := p.GetCacheEntry(dir, cmd, ttlSec); hit && cached == staleVal {
						t.Fatalf("mid-flight HEAD mutation poisoned cache with %q", staleVal)
					}
				}
			case 5: // RunGit error inside git repo must not be cached
				beforeMeta, beforeErr := p.getGitRepoMetadata(dir)
				_, _ = p.RunGit(cmd, ctx, ttlSec, func([]string, string) (string, error) {
					return "", os.ErrDeadlineExceeded
				})
				if beforeErr == nil && beforeMeta != nil {
					if cached, hit := p.GetCacheEntry(dir, cmd, ttlSec); hit && cached == "" {
						t.Fatalf("git repo error was cached as empty output for %q", cmd)
					}
				}
			case 6: // Clear in-memory cache (simulates process restart)
				p.ClearGitCache()
			case 7: // Advance clock forward
				now = now.Add(3 * time.Second)
			case 8: // Step clock backward (clock skew)
				now = now.Add(-10 * time.Second)
			case 9: // Remove .git dir (must invalidate git cache immediately)
				_, hadGit := os.Stat(gitDir)
				_ = os.RemoveAll(gitDir)
				if hadGit == nil {
					if out, hit := p.GetCacheEntry(dir, cmd, ttlSec); hit && out != "" {
						t.Fatalf("cache hit with %q after removing .git dir", out)
					}
				}
			case 10: // Recreate .git dir in parentDir (must invalidate negative cache for both parent and sub)
				initRepo(bumpMtime())
			case 11: // Bump HEAD mtime externally
				if _, err := os.Stat(headPath); err == nil {
					nextMtime := bumpMtime()
					_ = os.Chtimes(headPath, nextMtime, nextMtime)
				}
			}
		}

		// Final invariants: bounded non-git cache and no leaked .tmp files.
		if nonGit, err := readPersistentNonGitCache(procA.getNonGitCachePath()); err == nil && nonGit != nil {
			if len(nonGit.Entries) > maxNonGitCacheEntries {
				t.Fatalf("non-git cache exceeded cap: %d > %d", len(nonGit.Entries), maxNonGitCacheEntries)
			}
		}
		if entries, err := os.ReadDir(filepath.Join(cacheRoot, "git-cache")); err == nil {
			for _, e := range entries {
				if strings.HasSuffix(e.Name(), ".tmp") {
					t.Fatalf("leaked temp file in git-cache dir: %s", e.Name())
				}
			}
		}
	})
}
