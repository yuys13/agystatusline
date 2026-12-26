package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

type CwdResolver interface {
	GetCwd() string
	GetWorkspaceCurrentDir() string
	GetWorkspaceProjectDir() string
}

type GitRepoMetadata struct {
	CachePath    string
	HeadMtimeMS  int64
	IndexMtimeMS int64
}

type GitCacheEntryInternal struct {
	Output       *string `json:"output"`
	CreatedAt    int64   `json:"createdAt"`
	HeadMtimeMS  int64   `json:"headMtimeMs"`
	IndexMtimeMS int64   `json:"indexMtimeMs"`
}

type PersistentGitCacheInternal struct {
	Version int                              `json:"version"`
	CWD     string                           `json:"cwd"`
	Entries map[string]GitCacheEntryInternal `json:"entries"`
}

type NonGitCacheEntryInternal struct {
	CreatedAt int64 `json:"createdAt"`
}

type PersistentNonGitCacheInternal struct {
	Version int                                 `json:"version"`
	Entries map[string]NonGitCacheEntryInternal `json:"entries"`
}

const (
	GitCacheSchemaVersion    = 1
	NonGitCacheSchemaVersion = 1
	maxNonGitCacheEntries    = 256
	defaultCacheLockTimeout  = 50 * time.Millisecond
)

type gitCacheStore struct {
	cacheDir        string
	cacheDirMutex   sync.RWMutex
	gitCommandCache map[string]GitCacheEntryInternal
	nonGitCache     map[string]NonGitCacheEntryInternal
	gitCacheMutex   sync.Mutex
	nowFunc         func() time.Time
	lockTimeout     time.Duration
}

func newGitCacheStore(dir string, nowFn func() time.Time) *gitCacheStore {
	if nowFn == nil {
		nowFn = time.Now
	}
	return &gitCacheStore{
		cacheDir:        dir,
		gitCommandCache: make(map[string]GitCacheEntryInternal),
		nonGitCache:     make(map[string]NonGitCacheEntryInternal),
		nowFunc:         nowFn,
		lockTimeout:     defaultCacheLockTimeout,
	}
}

func (s *gitCacheStore) nowMs() int64 {
	return s.nowFunc().UnixNano() / int64(time.Millisecond)
}

var defaultGitCacheStore = newGitCacheStore("", time.Now)

// SetCacheDir sets the root cache directory (primarily for testing).
func SetCacheDir(path string) {
	defaultGitCacheStore.SetCacheDir(path)
}

func (s *gitCacheStore) SetCacheDir(path string) {
	s.cacheDirMutex.Lock()
	defer s.cacheDirMutex.Unlock()
	s.cacheDir = path
}

func getCacheDir() string {
	return defaultGitCacheStore.getCacheDir()
}

func (s *gitCacheStore) getCacheDir() string {
	s.cacheDirMutex.RLock()
	defer s.cacheDirMutex.RUnlock()
	if s.cacheDir != "" {
		return s.cacheDir
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".cache", "agystatusline")
}

func (s *gitCacheStore) getRepoCachePath(gitDir string, normalizedCwd string) string {
	hash := sha256.New()
	hash.Write([]byte(gitDir))
	hash.Write([]byte{0})
	hash.Write([]byte(normalizedCwd))
	repoHash := hex.EncodeToString(hash.Sum(nil))[:16]
	return filepath.Join(s.getCacheDir(), "git-cache", fmt.Sprintf("git-%s.json", repoHash))
}

func getNonGitCachePath() string {
	return defaultGitCacheStore.getNonGitCachePath()
}

func (s *gitCacheStore) getNonGitCachePath() string {
	return filepath.Join(s.getCacheDir(), "git-cache", "non-git-cache.json")
}

func getMtimeMs(filePath string) int64 {
	stat, err := os.Stat(filePath)
	if err != nil {
		return 0
	}
	return stat.ModTime().UnixNano() / int64(time.Millisecond)
}

func normalizeDirectory(candidate string) (string, error) {
	resolved, err := filepath.Abs(candidate)
	if err != nil {
		return "", err
	}
	stat, err := os.Stat(resolved)
	if err != nil {
		return "", err
	}
	if stat.IsDir() {
		return resolved, nil
	}
	return filepath.Dir(resolved), nil
}

func readGitDirFile(gitFilePath string) (string, error) {
	contentBytes, err := os.ReadFile(gitFilePath)
	if err != nil {
		return "", err
	}
	content := strings.TrimSpace(string(contentBytes))
	if strings.HasPrefix(strings.ToLower(content), "gitdir:") {
		target := strings.TrimSpace(content[7:])
		if filepath.IsAbs(target) {
			return target, nil
		}
		return filepath.Abs(filepath.Join(filepath.Dir(gitFilePath), target))
	}
	return "", errors.New("not a gitdir file")
}

func discoverGitDir(startDir string) (string, error) {
	current := startDir
	for {
		gitPath := filepath.Join(current, ".git")
		stat, err := os.Stat(gitPath)
		if err == nil {
			if stat.IsDir() {
				return gitPath, nil
			}
			// check if it's a file (worktree link)
			target, err := readGitDirFile(gitPath)
			if err == nil {
				return target, nil
			}
		}

		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}
	return "", errors.New("git directory not found")
}

func resolveCommonDir(gitDir string) string {
	commondirFile := filepath.Join(gitDir, "commondir")
	contentBytes, err := os.ReadFile(commondirFile)
	if err != nil {
		return gitDir
	}
	target := strings.TrimSpace(string(contentBytes))
	if target == "" {
		return gitDir
	}
	if filepath.IsAbs(target) {
		return target
	}
	return filepath.Clean(filepath.Join(gitDir, target))
}

func getHeadMtimeMs(gitDir string) int64 {
	headPath := filepath.Join(gitDir, "HEAD")
	maxMtime := getMtimeMs(headPath)

	commonDir := resolveCommonDir(gitDir)

	contentBytes, err := os.ReadFile(headPath)
	if err == nil {
		content := strings.TrimSpace(string(contentBytes))
		if strings.HasPrefix(content, "ref:") {
			refRel := strings.TrimSpace(strings.TrimPrefix(content, "ref:"))
			if filepath.IsLocal(refRel) {
				refPath := filepath.Join(commonDir, refRel)
				if refMtime := getMtimeMs(refPath); refMtime > maxMtime {
					maxMtime = refMtime
				}
				if gitDir != commonDir {
					wtRefPath := filepath.Join(gitDir, refRel)
					if wtRefMtime := getMtimeMs(wtRefPath); wtRefMtime > maxMtime {
						maxMtime = wtRefMtime
					}
				}
			}
		}
	}

	packedRefsPath := filepath.Join(commonDir, "packed-refs")
	if packedMtime := getMtimeMs(packedRefsPath); packedMtime > maxMtime {
		maxMtime = packedMtime
	}

	return maxMtime
}

func getGitRepoMetadata(cwd string) (*GitRepoMetadata, error) {
	return defaultGitCacheStore.getGitRepoMetadata(cwd)
}

func (s *gitCacheStore) getGitRepoMetadata(cwd string) (*GitRepoMetadata, error) {
	if cwd == "" {
		return nil, errors.New("empty cwd")
	}

	startDir, err := normalizeDirectory(cwd)
	if err != nil {
		return nil, err
	}

	gitDir, err := discoverGitDir(startDir)
	if err != nil {
		return nil, err
	}

	return &GitRepoMetadata{
		CachePath:    s.getRepoCachePath(gitDir, startDir),
		HeadMtimeMS:  getHeadMtimeMs(gitDir),
		IndexMtimeMS: getMtimeMs(filepath.Join(gitDir, "index")),
	}, nil
}

func readPersistentCache(cachePath string) (cache *PersistentGitCacheInternal, err error) {
	file, err := os.Open(cachePath)
	if err != nil {
		return nil, err
	}
	defer func() {
		if cErr := file.Close(); cErr != nil && err == nil {
			err = cErr
		}
	}()

	var res PersistentGitCacheInternal
	decoder := json.NewDecoder(file)
	if err = decoder.Decode(&res); err != nil {
		return nil, err
	}

	if res.Version != GitCacheSchemaVersion {
		return nil, errors.New("invalid cache version")
	}

	return &res, nil
}

func writeJSONAtomic(cachePath string, payload any) {
	dir := filepath.Dir(cachePath)
	err := os.MkdirAll(dir, 0755)
	if err != nil {
		return
	}

	file, err := os.CreateTemp(dir, filepath.Base(cachePath)+".*.tmp")
	if err != nil {
		return
	}
	tempPath := file.Name()
	var success bool
	defer func() {
		_ = file.Close()
		if !success {
			_ = os.Remove(tempPath) // clean up temp file if rename failed
		}
	}()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(payload); err != nil {
		return
	}
	if err := file.Close(); err != nil {
		return
	}

	if err := os.Rename(tempPath, cachePath); err == nil {
		success = true
	}
}

func writePersistentCache(cachePath string, cache *PersistentGitCacheInternal) {
	writeJSONAtomic(cachePath, cache)
}

func readPersistentNonGitCache(cachePath string) (cache *PersistentNonGitCacheInternal, err error) {
	file, err := os.Open(cachePath)
	if err != nil {
		return nil, err
	}
	defer func() {
		if cErr := file.Close(); cErr != nil && err == nil {
			err = cErr
		}
	}()

	var res PersistentNonGitCacheInternal
	decoder := json.NewDecoder(file)
	if err = decoder.Decode(&res); err != nil {
		return nil, err
	}

	if res.Version != NonGitCacheSchemaVersion {
		return nil, errors.New("invalid non-git cache version")
	}
	if res.Entries == nil {
		res.Entries = make(map[string]NonGitCacheEntryInternal)
	}

	return &res, nil
}

func writePersistentNonGitCache(cachePath string, cache *PersistentNonGitCacheInternal) {
	writeJSONAtomic(cachePath, cache)
}

func checkNonGitEntryFresh(normalizedDir string, entry NonGitCacheEntryInternal, ttlMs int64, now int64) (fresh bool, hasGit bool) {
	// Invalidate immediately if a .git directory/file appears in this dir or any parent (e.g., git init).
	if _, err := discoverGitDir(normalizedDir); err == nil {
		return false, true
	}
	if ttlMs <= 0 || now < entry.CreatedAt || now-entry.CreatedAt > ttlMs {
		return false, false
	}
	return true, false
}

func (s *gitCacheStore) removePersistentNonGitEntry(normalizedDir string) {
	nonGitPath := s.getNonGitCachePath()
	withCacheFileLock(nonGitPath, s.lockTimeout, func() {
		pCache, readErr := readPersistentNonGitCache(nonGitPath)
		if readErr != nil || pCache == nil {
			return
		}
		if _, exists := pCache.Entries[normalizedDir]; !exists {
			return
		}
		delete(pCache.Entries, normalizedDir)
		writePersistentNonGitCache(nonGitPath, pCache)
	})
}

func pruneAndCapNonGitEntries(entries map[string]NonGitCacheEntryInternal, ttlMs int64, now int64) {
	for k, e := range entries {
		if now < e.CreatedAt || now-e.CreatedAt > ttlMs {
			delete(entries, k)
		}
	}
	if len(entries) <= maxNonGitCacheEntries {
		return
	}

	type kv struct {
		key       string
		createdAt int64
	}
	items := make([]kv, 0, len(entries))
	for k, e := range entries {
		items = append(items, kv{key: k, createdAt: e.CreatedAt})
	}
	slices.SortFunc(items, func(a, b kv) int {
		if a.createdAt < b.createdAt {
			return -1
		}
		if a.createdAt > b.createdAt {
			return 1
		}
		if a.key < b.key {
			return -1
		}
		if a.key > b.key {
			return 1
		}
		return 0
	})

	excess := len(entries) - maxNonGitCacheEntries
	for i := range excess {
		delete(entries, items[i].key)
	}
}

func isCacheEntryFresh(entry GitCacheEntryInternal, metadata *GitRepoMetadata, ttlMs int64, now int64) bool {
	if ttlMs <= 0 || now < entry.CreatedAt {
		return false
	}
	if metadata != nil {
		if entry.HeadMtimeMS != metadata.HeadMtimeMS || entry.IndexMtimeMS != metadata.IndexMtimeMS {
			return false
		}
	} else if entry.HeadMtimeMS != 0 || entry.IndexMtimeMS != 0 {
		return false
	}
	return now-entry.CreatedAt <= ttlMs
}

// ResolveGitCwd resolves the CWD from candidate paths inside the context.
func ResolveGitCwd(ctx CwdResolver) string {
	candidates := []string{
		ctx.GetCwd(),
		ctx.GetWorkspaceCurrentDir(),
		ctx.GetWorkspaceProjectDir(),
	}
	for _, c := range candidates {
		if strings.TrimSpace(c) != "" {
			return c
		}
	}
	return ""
}

// GetCacheEntry checks the cache (memory, then file) and returns the output if fresh.
func GetCacheEntry(cwd string, command string, ttlSeconds int) (string, bool) {
	return defaultGitCacheStore.GetCacheEntry(cwd, command, ttlSeconds)
}

func (s *gitCacheStore) GetCacheEntry(cwd string, command string, ttlSeconds int) (string, bool) {
	if ttlSeconds <= 0 {
		return "", false
	}

	s.gitCacheMutex.Lock()
	defer s.gitCacheMutex.Unlock()

	now := s.nowMs()
	ttlMs := int64(ttlSeconds) * 1000

	normalizedDir, normErr := normalizeDirectory(cwd)
	if normErr == nil {
		if entry, exists := s.nonGitCache[normalizedDir]; exists {
			fresh, hasGit := checkNonGitEntryFresh(normalizedDir, entry, ttlMs, now)
			if fresh {
				return "", true
			}
			delete(s.nonGitCache, normalizedDir)
			if hasGit {
				s.removePersistentNonGitEntry(normalizedDir)
			}
		} else if pCache, pErr := readPersistentNonGitCache(s.getNonGitCachePath()); pErr == nil && pCache != nil {
			if entry, exists := pCache.Entries[normalizedDir]; exists {
				fresh, hasGit := checkNonGitEntryFresh(normalizedDir, entry, ttlMs, now)
				if fresh {
					s.nonGitCache[normalizedDir] = entry
					return "", true
				}
				if hasGit {
					s.removePersistentNonGitEntry(normalizedDir)
				}
			}
		}
	}

	metadata, err := s.getGitRepoMetadata(cwd)

	memoryKey := fmt.Sprintf("%s|%s", command, cwd)
	if entry, exists := s.gitCommandCache[memoryKey]; exists {
		if isCacheEntryFresh(entry, metadata, ttlMs, now) {
			if entry.Output == nil {
				return "", true
			}
			return *entry.Output, true
		}
		delete(s.gitCommandCache, memoryKey)
	}

	if err == nil && metadata != nil && normErr == nil {
		pCache, err := readPersistentCache(metadata.CachePath)
		if err == nil && pCache != nil && pCache.CWD == normalizedDir {
			if entry, exists := pCache.Entries[command]; exists {
				if isCacheEntryFresh(entry, metadata, ttlMs, now) {
					s.gitCommandCache[memoryKey] = entry // populate memory cache
					if entry.Output == nil {
						return "", true
					}
					return *entry.Output, true
				}
			}
		}
	}

	return "", false
}

// SetCacheEntry stores a cache entry both in memory and persistently in file cache.
func SetCacheEntry(cwd string, command string, output string, timestampMS int64, ttlSeconds int) {
	defaultGitCacheStore.SetCacheEntry(cwd, command, output, timestampMS, ttlSeconds)
}

func (s *gitCacheStore) SetCacheEntry(cwd string, command string, output string, timestampMS int64, ttlSeconds int) {
	s.setCacheEntryWithSnapshot(cwd, command, output, timestampMS, ttlSeconds, nil, false)
}

func (s *gitCacheStore) setCacheEntryWithSnapshot(
	cwd string,
	command string,
	output string,
	timestampMS int64,
	ttlSeconds int,
	expectedMeta *GitRepoMetadata,
	hadMetaCheck bool,
) {
	if ttlSeconds <= 0 {
		return
	}

	s.gitCacheMutex.Lock()
	defer s.gitCacheMutex.Unlock()

	metadata, err := s.getGitRepoMetadata(cwd)
	if hadMetaCheck {
		if expectedMeta != nil {
			if err != nil || metadata == nil ||
				metadata.CachePath != expectedMeta.CachePath ||
				metadata.HeadMtimeMS != expectedMeta.HeadMtimeMS ||
				metadata.IndexMtimeMS != expectedMeta.IndexMtimeMS {
				return
			}
		} else if err == nil && metadata != nil {
			return
		}
	}

	var headMtime, indexMtime int64
	if err == nil && metadata != nil {
		headMtime = metadata.HeadMtimeMS
		indexMtime = metadata.IndexMtimeMS
	}

	var outputPtr *string
	if output != "" {
		outVal := output
		outputPtr = &outVal
	}

	entry := GitCacheEntryInternal{
		Output:       outputPtr,
		CreatedAt:    timestampMS,
		HeadMtimeMS:  headMtime,
		IndexMtimeMS: indexMtime,
	}

	memoryKey := fmt.Sprintf("%s|%s", command, cwd)
	now := s.nowMs()

	if err == nil && metadata != nil {
		normalizedDir, normErr := normalizeDirectory(cwd)
		if normErr != nil {
			return
		}

		s.gitCommandCache[memoryKey] = entry
		_, wasNonGit := s.nonGitCache[normalizedDir]
		if wasNonGit {
			delete(s.nonGitCache, normalizedDir)
		}

		withCacheFileLock(metadata.CachePath, s.lockTimeout, func() {
			pCache, _ := readPersistentCache(metadata.CachePath)
			if pCache == nil || pCache.CWD != normalizedDir {
				pCache = &PersistentGitCacheInternal{
					Version: GitCacheSchemaVersion,
					CWD:     normalizedDir,
					Entries: make(map[string]GitCacheEntryInternal),
				}
			} else if pCache.Entries == nil {
				pCache.Entries = make(map[string]GitCacheEntryInternal)
			}
			if hadMetaCheck {
				if existing, ok := pCache.Entries[command]; ok &&
					existing.HeadMtimeMS == entry.HeadMtimeMS &&
					existing.IndexMtimeMS == entry.IndexMtimeMS &&
					existing.CreatedAt > entry.CreatedAt &&
					existing.CreatedAt <= now {
					s.gitCommandCache[memoryKey] = existing
					return
				}
			}
			pCache.Entries[command] = entry
			writePersistentCache(metadata.CachePath, pCache)
		})

		if wasNonGit {
			s.removePersistentNonGitEntry(normalizedDir)
		} else if pNonGit, readErr := readPersistentNonGitCache(s.getNonGitCachePath()); readErr == nil && pNonGit != nil {
			if _, exists := pNonGit.Entries[normalizedDir]; exists {
				s.removePersistentNonGitEntry(normalizedDir)
			}
		}
	} else if output == "" {
		if normalizedDir, normErr := normalizeDirectory(cwd); normErr == nil {
			nonGitEntry := NonGitCacheEntryInternal{CreatedAt: timestampMS}
			s.nonGitCache[normalizedDir] = nonGitEntry

			nonGitPath := s.getNonGitCachePath()
			withCacheFileLock(nonGitPath, s.lockTimeout, func() {
				pCache, _ := readPersistentNonGitCache(nonGitPath)
				if pCache == nil {
					pCache = &PersistentNonGitCacheInternal{
						Version: NonGitCacheSchemaVersion,
						Entries: make(map[string]NonGitCacheEntryInternal),
					}
				}
				if hadMetaCheck {
					if existing, ok := pCache.Entries[normalizedDir]; ok &&
						existing.CreatedAt > nonGitEntry.CreatedAt &&
						existing.CreatedAt <= now {
						s.nonGitCache[normalizedDir] = existing
						return
					}
				}
				pCache.Entries[normalizedDir] = nonGitEntry
				pruneNow := timestampMS
				if hadMetaCheck {
					pruneNow = max(timestampMS, now)
				}
				pruneAndCapNonGitEntries(pCache.Entries, int64(ttlSeconds)*1000, pruneNow)
				writePersistentNonGitCache(nonGitPath, pCache)
			})
		}
	} else {
		s.gitCommandCache[memoryKey] = entry
	}
}

// ClearGitCache clears in-memory caches.
func ClearGitCache() {
	defaultGitCacheStore.ClearGitCache()
}

func (s *gitCacheStore) ClearGitCache() {
	s.gitCacheMutex.Lock()
	defer s.gitCacheMutex.Unlock()
	s.gitCommandCache = make(map[string]GitCacheEntryInternal)
	s.nonGitCache = make(map[string]NonGitCacheEntryInternal)
}

// RunGit runs a git command and caches the result.
func RunGit(command string, ctx CwdResolver, ttlSeconds int, runCommandFunc func(args []string, cwd string) (string, error)) (string, error) {
	return defaultGitCacheStore.RunGit(command, ctx, ttlSeconds, runCommandFunc)
}

func (s *gitCacheStore) RunGit(command string, ctx CwdResolver, ttlSeconds int, runCommandFunc func(args []string, cwd string) (string, error)) (string, error) {
	cwd := ResolveGitCwd(ctx)
	if cwd == "" {
		return "", errors.New("cannot resolve CWD")
	}

	if output, hit := s.GetCacheEntry(cwd, command, ttlSeconds); hit {
		return output, nil
	}

	args := strings.Fields(command)
	if len(args) == 0 {
		return "", errors.New("empty command")
	}

	var expectedMeta *GitRepoMetadata
	if beforeMeta, beforeErr := s.getGitRepoMetadata(cwd); beforeErr == nil && beforeMeta != nil {
		expectedMeta = beforeMeta
	}
	execStartMs := s.nowMs()

	output, err := runCommandFunc(args, cwd)
	if err != nil {
		if expectedMeta == nil {
			s.setCacheEntryWithSnapshot(cwd, command, "", execStartMs, ttlSeconds, nil, true)
		}
		return "", err
	}

	trimmedOutput := strings.TrimSpace(output)
	s.setCacheEntryWithSnapshot(cwd, command, trimmedOutput, execStartMs, ttlSeconds, expectedMeta, true)
	return trimmedOutput, nil
}
