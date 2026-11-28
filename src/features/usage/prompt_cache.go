package usage

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"
)

const (
	// shortCacheLifetime and longCacheLifetime are the two lifetimes of the
	// prompt cache; each request that reads or writes it starts it again.
	shortCacheLifetime = 5 * time.Minute
	longCacheLifetime  = time.Hour
	// transcriptTailSize is how much of the end of a transcript is read to
	// find its latest request.
	transcriptTailSize = 512 * 1024
	// transcriptsToRead bounds the sessions read in a worktree, newest first.
	transcriptsToRead = 3
)

// transcriptFolderCharacters are the characters Claude Code replaces with a
// dash when it names the transcript folder of a working directory.
var transcriptFolderCharacters = regexp.MustCompile(`[^a-zA-Z0-9]`)

// PromptCache tells until when the prompt cache of the latest Claude Code
// request in a worktree stays warm: resuming before ExpiresAt reads the
// conversation from the cache instead of paying for it again.
type PromptCache struct {
	WorktreePath    string    `json:"worktreePath"`
	LastRequestAt   time.Time `json:"lastRequestAt"`
	ExpiresAt       time.Time `json:"expiresAt"`
	LifetimeMinutes int       `json:"lifetimeMinutes"`
}

type cacheEntry struct {
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	Cwd       string    `json:"cwd"`
	Message   struct {
		Usage *struct {
			CacheCreation struct {
				OneHour    int64 `json:"ephemeral_1h_input_tokens"`
				FiveMinute int64 `json:"ephemeral_5m_input_tokens"`
			} `json:"cache_creation"`
		} `json:"usage"`
	} `json:"message"`
}

// PromptCaches returns the warm prompt caches among the worktrees; a
// worktree without one is left out.
func (service *Service) PromptCaches(worktreePaths []string) []PromptCache {
	return promptCaches(service.tracker.projectsDirectory, worktreePaths, service.tracker.now())
}

func promptCaches(projectsDirectory string, worktreePaths []string, now time.Time) []PromptCache {
	caches := []PromptCache{}
	if projectsDirectory == "" {
		return caches
	}
	for _, worktreePath := range worktreePaths {
		cache, found := latestPromptCache(projectsDirectory, worktreePath)
		if found && cache.ExpiresAt.After(now) {
			caches = append(caches, cache)
		}
	}
	return caches
}

// transcriptFolder is the folder of the Claude Code transcripts of a
// working directory.
func transcriptFolder(projectsDirectory string, worktreePath string) string {
	return filepath.Join(projectsDirectory, transcriptFolderCharacters.ReplaceAllString(worktreePath, "-"))
}

// latestPromptCache reads the latest request among the newest transcripts of
// a worktree.
func latestPromptCache(projectsDirectory string, worktreePath string) (PromptCache, bool) {
	files, _ := filepath.Glob(filepath.Join(transcriptFolder(projectsDirectory, worktreePath), "*.jsonl"))
	type transcript struct {
		path     string
		modified time.Time
	}
	transcripts := []transcript{}
	for _, file := range files {
		if information, err := os.Stat(file); err == nil {
			transcripts = append(transcripts, transcript{path: file, modified: information.ModTime()})
		}
	}
	slices.SortFunc(transcripts, func(left transcript, right transcript) int {
		return right.modified.Compare(left.modified)
	})

	best, found := PromptCache{}, false
	for position, file := range transcripts {
		// A transcript written before the best request found cannot hold a later one.
		if position >= transcriptsToRead || (found && file.modified.Before(best.LastRequestAt)) {
			break
		}
		if cache, ok := lastRequestOf(file.path, worktreePath); ok && (!found || cache.LastRequestAt.After(best.LastRequestAt)) {
			best, found = cache, true
		}
	}
	return best, found
}

// lastRequestOf finds the latest answer of a transcript and the lifetime of
// the cache it used: one hour when the latest cache write was a one hour one.
func lastRequestOf(path string, worktreePath string) (PromptCache, bool) {
	lines := tailLines(path)
	cache, found := PromptCache{WorktreePath: worktreePath}, false
	lifetime := time.Duration(0)
	for position := len(lines) - 1; position >= 0 && lifetime == 0; position-- {
		var entry cacheEntry
		if json.Unmarshal(lines[position], &entry) != nil || entry.Type != "assistant" || entry.Message.Usage == nil {
			continue
		}
		if entry.Cwd != "" && filepath.Clean(entry.Cwd) != filepath.Clean(worktreePath) {
			continue
		}
		if !found {
			cache.LastRequestAt, found = entry.Timestamp, true
		}
		// A request that only read the cache keeps the lifetime it was written with.
		switch creation := entry.Message.Usage.CacheCreation; {
		case creation.OneHour > 0:
			lifetime = longCacheLifetime
		case creation.FiveMinute > 0:
			lifetime = shortCacheLifetime
		}
	}
	if !found {
		return cache, false
	}
	if lifetime == 0 {
		lifetime = shortCacheLifetime
	}
	cache.ExpiresAt = cache.LastRequestAt.Add(lifetime)
	cache.LifetimeMinutes = int(lifetime / time.Minute)
	return cache, true
}

// tailLines returns the complete lines at the end of a file.
func tailLines(path string) [][]byte {
	handle, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer handle.Close()
	information, err := handle.Stat()
	if err != nil {
		return nil
	}
	start := max(information.Size()-transcriptTailSize, 0)
	if _, err := handle.Seek(start, io.SeekStart); err != nil {
		return nil
	}
	content, err := io.ReadAll(handle)
	if err != nil {
		return nil
	}
	lines := bytes.Split(content, []byte("\n"))
	// The first line is cut when the tail starts inside the file.
	if start > 0 && len(lines) > 0 {
		lines = lines[1:]
	}
	return lines
}
