package kimi

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/overdrive-app/overdrive/src/features/agents"
)

const (
	// sessionIndexName lists the sessions of Kimi Code, one JSON record per
	// line, the newest last.
	sessionIndexName = "session_index.jsonl"
	// sessionStateName is the metadata file in the folder of a session.
	sessionStateName = "state.json"
)

type indexedSession struct {
	SessionID        string `json:"sessionId"`
	SessionDirectory string `json:"sessionDir"`
	WorkingDirectory string `json:"workDir"`
}

// findSession returns the newest session of the working directory whose state
// was written after startedAfter.
func findSession(indexPath string, workingDirectory string, startedAfter time.Time) (string, error) {
	content, err := os.ReadFile(indexPath)
	if err != nil {
		return "", agents.ErrSessionUnknown
	}
	wanted := resolvedPath(workingDirectory)
	lines := bytes.Split(content, []byte("\n"))
	for index := len(lines) - 1; index >= 0; index-- {
		var session indexedSession
		// A line being written is read whole the next time.
		if json.Unmarshal(lines[index], &session) != nil || session.SessionID == "" {
			continue
		}
		if resolvedPath(session.WorkingDirectory) != wanted {
			continue
		}
		state, err := os.Stat(filepath.Join(session.SessionDirectory, sessionStateName))
		if err == nil && !state.ModTime().Before(startedAfter) {
			return session.SessionID, nil
		}
	}
	return "", agents.ErrSessionUnknown
}

// resolvedPath follows symbolic links, as Kimi Code may record either path.
func resolvedPath(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return filepath.Clean(path)
}
