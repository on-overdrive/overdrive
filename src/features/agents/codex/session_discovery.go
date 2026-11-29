package codex

import (
	"bufio"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/features/agents"
)

const maximumMetadataLineSize = 1024 * 1024

func defaultSessionsDirectory() string {
	if codexHome := os.Getenv("CODEX_HOME"); codexHome != "" {
		return filepath.Join(codexHome, "sessions")
	}
	homeDirectory, _ := os.UserHomeDir()
	return filepath.Join(homeDirectory, ".codex", "sessions")
}

// sessionMetadata is the first line of a Codex rollout file. Recent versions
// wrap it in a "session_meta" record; older ones write it directly.
type sessionMetadata struct {
	Type    string `json:"type"`
	ID      string `json:"id"`
	Cwd     string `json:"cwd"`
	Payload *struct {
		ID  string `json:"id"`
		Cwd string `json:"cwd"`
	} `json:"payload"`
}

// findSession returns the identifier of the newest rollout file modified
// after startedAfter whose working directory is the given one.
func findSession(sessionsDirectory string, workingDirectory string, startedAfter time.Time) (string, error) {
	var newestIdentifier string
	var newestTime time.Time

	_ = filepath.WalkDir(sessionsDirectory, func(path string, entry fs.DirEntry, walkError error) error {
		if walkError != nil || entry.IsDir() || !strings.HasPrefix(entry.Name(), "rollout-") || !strings.HasSuffix(entry.Name(), ".jsonl") {
			return nil
		}
		information, err := entry.Info()
		if err != nil || information.ModTime().Before(startedAfter) {
			return nil
		}
		identifier, directory := readMetadata(path)
		if identifier == "" || filepath.Clean(directory) != filepath.Clean(workingDirectory) {
			return nil
		}
		if information.ModTime().After(newestTime) {
			newestTime = information.ModTime()
			newestIdentifier = identifier
		}
		return nil
	})

	if newestIdentifier == "" {
		return "", agents.ErrSessionUnknown
	}
	return newestIdentifier, nil
}

// Transcript returns the rollout file of a session.
func (provider *Provider) Transcript(sessionIdentifier string) string {
	if sessionIdentifier == "" {
		return ""
	}
	var transcript string
	_ = filepath.WalkDir(provider.sessionsDirectory, func(path string, entry fs.DirEntry, walkError error) error {
		if walkError == nil && !entry.IsDir() && strings.HasSuffix(entry.Name(), "-"+sessionIdentifier+".jsonl") {
			transcript = path
			return fs.SkipAll
		}
		return nil
	})
	return transcript
}

func readMetadata(path string) (string, string) {
	file, err := os.Open(path)
	if err != nil {
		return "", ""
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), maximumMetadataLineSize)
	if !scanner.Scan() {
		return "", ""
	}
	var metadata sessionMetadata
	if err := json.Unmarshal(scanner.Bytes(), &metadata); err != nil {
		return "", ""
	}
	if metadata.Payload != nil {
		return metadata.Payload.ID, metadata.Payload.Cwd
	}
	return metadata.ID, metadata.Cwd
}
