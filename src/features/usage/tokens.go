package usage

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// maximumTranscriptLine bounds a line of a transcript, which can hold a
// large tool result.
const maximumTranscriptLine = 16 * 1024 * 1024

// Tokens counts the tokens Claude Code used in a window, by kind.
type Tokens struct {
	Input         int64 `json:"input"`
	Output        int64 `json:"output"`
	CacheCreation int64 `json:"cacheCreation"`
	CacheRead     int64 `json:"cacheRead"`
	Total         int64 `json:"total"`
}

type transcriptEntry struct {
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	RequestID string    `json:"requestId"`
	Message   struct {
		ID    string `json:"id"`
		Usage struct {
			InputTokens         int64 `json:"input_tokens"`
			OutputTokens        int64 `json:"output_tokens"`
			CacheCreationTokens int64 `json:"cache_creation_input_tokens"`
			CacheReadTokens     int64 `json:"cache_read_input_tokens"`
		} `json:"usage"`
	} `json:"message"`
}

// countTokens reads the transcripts changed since the start of a window and
// adds up the usage of the answers given in it. An answer written on several
// lines counts once.
func countTokens(projectsDirectory string, since time.Time) Tokens {
	tokens := Tokens{}
	files, _ := filepath.Glob(filepath.Join(projectsDirectory, "*", "*.jsonl"))
	seen := map[string]bool{}
	for _, file := range files {
		if info, err := os.Stat(file); err != nil || info.ModTime().Before(since) {
			continue
		}
		readTranscript(file, since, seen, &tokens)
	}
	tokens.Total = tokens.Input + tokens.Output + tokens.CacheCreation + tokens.CacheRead
	return tokens
}

func readTranscript(file string, since time.Time, seen map[string]bool, tokens *Tokens) {
	handle, err := os.Open(file)
	if err != nil {
		return
	}
	defer handle.Close()
	scanner := bufio.NewScanner(handle)
	scanner.Buffer(make([]byte, 0, 64*1024), maximumTranscriptLine)
	for scanner.Scan() {
		line := scanner.Bytes()
		if !strings.Contains(string(line), `"usage"`) {
			continue
		}
		var entry transcriptEntry
		if json.Unmarshal(line, &entry) != nil || entry.Type != "assistant" || entry.Timestamp.Before(since) {
			continue
		}
		key := entry.Message.ID + ":" + entry.RequestID
		if entry.Message.ID != "" && seen[key] {
			continue
		}
		seen[key] = true
		usage := entry.Message.Usage
		tokens.Input += usage.InputTokens
		tokens.Output += usage.OutputTokens
		tokens.CacheCreation += usage.CacheCreationTokens
		tokens.CacheRead += usage.CacheReadTokens
	}
}
