package onboarding

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// transcriptLinesRead bounds how far a transcript is read for its folder:
// the first lines carry it, the rest is the conversation.
const transcriptLinesRead = 40

// maximumTranscriptLine skips lines longer than this, such as pasted files.
const maximumTranscriptLine = 1 << 20

// ClaudeCodeSessions reads the transcripts Claude Code keeps under
// directory, one folder per working directory and one file per session.
func ClaudeCodeSessions(directory string) Source {
	return func() ([]FoundSession, error) {
		transcripts, err := filepath.Glob(filepath.Join(directory, "*", "*.jsonl"))
		if err != nil {
			return nil, err
		}
		sessions := []FoundSession{}
		for _, transcript := range transcripts {
			information, err := os.Stat(transcript)
			if err != nil {
				continue
			}
			workingDirectory, startedAt := readTranscriptStart(transcript)
			if workingDirectory == "" {
				continue
			}
			if startedAt.IsZero() {
				startedAt = information.ModTime()
			}
			sessions = append(sessions, FoundSession{
				ProviderIdentifier: ClaudeCode,
				Identifier:         strings.TrimSuffix(filepath.Base(transcript), ".jsonl"),
				Directory:          workingDirectory,
				StartedAt:          startedAt,
				UpdatedAt:          information.ModTime(),
			})
		}
		return sessions, nil
	}
}

// readTranscriptStart returns the working directory of a transcript and
// when it started, from its first lines.
func readTranscriptStart(path string) (string, time.Time) {
	file, err := os.Open(path)
	if err != nil {
		return "", time.Time{}
	}
	defer func() { _ = file.Close() }()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 0, 64*1024), maximumTranscriptLine)
	for line := 0; line < transcriptLinesRead && scanner.Scan(); line++ {
		var entry struct {
			WorkingDirectory string    `json:"cwd"`
			Timestamp        time.Time `json:"timestamp"`
		}
		if json.Unmarshal(scanner.Bytes(), &entry) == nil && entry.WorkingDirectory != "" {
			return entry.WorkingDirectory, entry.Timestamp
		}
	}
	return "", time.Time{}
}
