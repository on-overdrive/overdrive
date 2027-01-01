package onboarding

import (
	"bufio"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// CodexSessions reads the rollouts Codex keeps under directory, by date,
// each opening with the metadata of its session.
func CodexSessions(directory string) Source {
	return func() ([]FoundSession, error) {
		sessions := []FoundSession{}
		err := filepath.WalkDir(directory, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				if path == directory {
					return err
				}
				return nil
			}
			if entry.IsDir() || !strings.HasPrefix(entry.Name(), "rollout-") || filepath.Ext(path) != ".jsonl" {
				return nil
			}
			if session, ok := readRollout(path); ok {
				sessions = append(sessions, session)
			}
			return nil
		})
		if os.IsNotExist(err) {
			return sessions, nil
		}
		return sessions, err
	}
}

// readRollout reads the metadata line that opens a rollout.
func readRollout(path string) (FoundSession, bool) {
	file, err := os.Open(path)
	if err != nil {
		return FoundSession{}, false
	}
	defer func() { _ = file.Close() }()
	information, err := file.Stat()
	if err != nil {
		return FoundSession{}, false
	}
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), maximumTranscriptLine)
	if !scanner.Scan() {
		return FoundSession{}, false
	}
	var line struct {
		Type    string `json:"type"`
		Payload struct {
			Identifier       string    `json:"id"`
			WorkingDirectory string    `json:"cwd"`
			Timestamp        time.Time `json:"timestamp"`
		} `json:"payload"`
	}
	if json.Unmarshal(scanner.Bytes(), &line) != nil || line.Type != "session_meta" ||
		line.Payload.Identifier == "" || line.Payload.WorkingDirectory == "" {
		return FoundSession{}, false
	}
	startedAt := line.Payload.Timestamp
	if startedAt.IsZero() {
		startedAt = information.ModTime()
	}
	return FoundSession{
		ProviderIdentifier: Codex,
		Identifier:         line.Payload.Identifier,
		Directory:          line.Payload.WorkingDirectory,
		StartedAt:          startedAt,
		UpdatedAt:          information.ModTime(),
	}, true
}
