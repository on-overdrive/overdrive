package usage

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

const (
	// shortCacheLifetime and longCacheLifetime are the two lifetimes of the
	// prompt cache; each request that reads or writes it starts it again.
	shortCacheLifetime = 5 * time.Minute
	longCacheLifetime  = time.Hour
	// transcriptTailSize is how much of the end of a transcript is read to
	// find its latest request.
	transcriptTailSize = 512 * 1024
	// syntheticModel marks the messages Claude Code writes itself, such as an
	// API error, which are no request to the model.
	syntheticModel = "<synthetic>"
)

// SessionLister gives the Claude Code sessions of the agents Overdrive ran
// that may still have a warm cache: running, or ended since a moment. They
// come newest first.
type SessionLister interface {
	ClaudeSessionsSince(since time.Time) []domain.AgentSession
}

// PromptCache tells until when the prompt cache of one agent session stays
// warm: resuming it before ExpiresAt reads the conversation from the cache
// instead of paying for it again.
type PromptCache struct {
	TaskID     string `json:"taskId"`
	TerminalID string `json:"terminalId"`
	// Running tells that the agent still runs in its terminal; an ended one
	// can be resumed.
	Running         bool      `json:"running"`
	LastRequestAt   time.Time `json:"lastRequestAt"`
	ExpiresAt       time.Time `json:"expiresAt"`
	LifetimeMinutes int       `json:"lifetimeMinutes"`
}

type cacheEntry struct {
	Type        string    `json:"type"`
	Timestamp   time.Time `json:"timestamp"`
	IsSidechain bool      `json:"isSidechain"`
	Message     struct {
		Model string `json:"model"`
		Usage *struct {
			InputTokens         int `json:"input_tokens"`
			CacheReadTokens     int `json:"cache_read_input_tokens"`
			CacheCreationTokens int `json:"cache_creation_input_tokens"`
			CacheCreation       struct {
				OneHour    int64 `json:"ephemeral_1h_input_tokens"`
				FiveMinute int64 `json:"ephemeral_5m_input_tokens"`
			} `json:"cache_creation"`
		} `json:"usage"`
	} `json:"message"`
}

// PromptCaches returns the warm prompt caches of the Claude Code agents
// Overdrive ran, one per session.
func (service *Service) PromptCaches() []PromptCache {
	if service.sessions == nil {
		return []PromptCache{}
	}
	now := service.tracker.now()
	return promptCaches(service.tracker.projectsDirectory, service.sessions.ClaudeSessionsSince(now.Add(-longCacheLifetime)), now)
}

func promptCaches(projectsDirectory string, sessions []domain.AgentSession, now time.Time) []PromptCache {
	caches := []PromptCache{}
	if projectsDirectory == "" {
		return caches
	}
	// A terminal shows its latest session, even when an earlier one there lasts longer.
	seenTerminals := map[string]bool{}
	for _, session := range sessions {
		if seenTerminals[session.TerminalID] {
			continue
		}
		seenTerminals[session.TerminalID] = true
		transcript := transcriptOf(projectsDirectory, session.ProviderSessionIdentifier)
		if transcript == "" {
			continue
		}
		cache, _, _, found := lastRequestOf(transcript)
		if !found || !cache.ExpiresAt.After(now) {
			continue
		}
		cache.TaskID, cache.TerminalID, cache.Running = session.TaskID, session.TerminalID, session.EndedAt == nil
		caches = append(caches, cache)
	}
	return caches
}

// transcriptOf finds the transcript of a session, which Claude Code names
// after it in the folder of its working directory.
func transcriptOf(projectsDirectory string, sessionIdentifier string) string {
	if sessionIdentifier == "" || filepath.Base(sessionIdentifier) != sessionIdentifier {
		return ""
	}
	matches, err := filepath.Glob(filepath.Join(projectsDirectory, "*", sessionIdentifier+".jsonl"))
	if err != nil || len(matches) == 0 {
		return ""
	}
	return matches[0]
}

// Conversation is what the transcript of a Claude Code session tells about
// the cost of resuming it.
type Conversation struct {
	// CacheExpiresAt is when its prompt cache stops being warm.
	CacheExpiresAt time.Time
	// ContextTokens is the size of the context of its latest request, which
	// resuming sends again.
	ContextTokens int
	// ContextWindow is the size of the context of the model, for the agents
	// Overdrive compacts itself; zero when unknown or when the agent compacts
	// at the chosen share on its own, as Claude Code does.
	ContextWindow int
	// Model answered the latest request; empty when unknown.
	Model string
	// LongCache is set when the conversation writes its cache for an hour.
	LongCache bool
}

// ReadConversation reads the latest request of a Claude Code session from
// its transcript.
func ReadConversation(projectsDirectory string, sessionIdentifier string) (Conversation, bool) {
	transcript := transcriptOf(projectsDirectory, sessionIdentifier)
	if transcript == "" {
		return Conversation{}, false
	}
	cache, contextTokens, model, found := lastRequestOf(transcript)
	return Conversation{
		CacheExpiresAt: cache.ExpiresAt,
		ContextTokens:  contextTokens,
		Model:          model,
		LongCache:      cache.LifetimeMinutes == int(longCacheLifetime/time.Minute),
	}, found
}

// lastRequestOf finds the latest request of a conversation to the model, the
// size of its context, the model that answered it and the lifetime of the
// cache it used: one hour when
// the latest cache write was a one hour one. Messages of subagents and
// messages Claude Code writes itself are left out.
func lastRequestOf(path string) (PromptCache, int, string, bool) {
	lines := tailLines(path)
	cache, contextTokens, model, found := PromptCache{}, 0, "", false
	lifetime := time.Duration(0)
	for position := len(lines) - 1; position >= 0 && lifetime == 0; position-- {
		var entry cacheEntry
		if json.Unmarshal(lines[position], &entry) != nil || entry.Type != "assistant" || entry.Message.Usage == nil {
			continue
		}
		if entry.IsSidechain || entry.Message.Model == syntheticModel {
			continue
		}
		if !found {
			usage := entry.Message.Usage
			cache.LastRequestAt, model, found = entry.Timestamp, entry.Message.Model, true
			contextTokens = usage.InputTokens + usage.CacheReadTokens + usage.CacheCreationTokens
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
		return cache, 0, "", false
	}
	if lifetime == 0 {
		lifetime = shortCacheLifetime
	}
	cache.ExpiresAt = cache.LastRequestAt.Add(lifetime)
	cache.LifetimeMinutes = int(lifetime / time.Minute)
	return cache, contextTokens, model, true
}

// tailLines returns the complete lines at the end of a file.
func tailLines(path string) [][]byte {
	handle, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer func() { _ = handle.Close() }()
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
