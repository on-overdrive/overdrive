package usage

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFolderTokensReadTheTranscriptsOfTheFolder(t *testing.T) {
	projects := t.TempDir()
	folder := "/Users/someone/Library/Application Support/overdrive/bots/1"
	directory := filepath.Join(projects, "-Users-someone-Library-Application-Support-overdrive-bots-1")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	recent := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
	content := `{"type":"assistant","timestamp":"2020-01-01T00:00:00Z","requestId":"a","message":{"id":"1","model":"m","usage":{"input_tokens":10,"output_tokens":5}}}
{"type":"assistant","timestamp":"` + recent + `","requestId":"b","message":{"id":"2","model":"m","usage":{"input_tokens":1,"output_tokens":2}}}
`
	if err := os.WriteFile(filepath.Join(directory, "s.jsonl"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	all, week := FolderTokens(projects, folder, time.Now().Add(-24*time.Hour))
	if all.Total != 18 || week.Total != 3 {
		t.Fatalf("all = %+v, week = %+v", all, week)
	}
}
