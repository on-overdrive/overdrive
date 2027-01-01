package usage

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// transcriptSample is a conversation whose answers read the results of tools,
// one of them written on two lines.
func transcriptSample() []string {
	answerLine := func(id string, minute int, content string) string {
		return fmt.Sprintf(`{"type":"assistant","sessionId":"session","requestId":"request","timestamp":"2026-12-11T15:%02d:00Z","message":{"id":%q,"model":"claude-opus-5-5","content":%s,"usage":{"output_tokens":10,"cache_creation_input_tokens":5000}}}`, minute, id, content)
	}
	return []string{
		`{"type":"user","sessionId":"session","message":{"content":"hello"}}`,
		answerLine("first", 1, `[{"type":"tool_use","id":"call-1","name":"Read"}]`),
		answerLine("first", 1, `[{"type":"tool_use","id":"call-2","name":"Bash"}]`),
		`{"type":"user","sessionId":"session","message":{"content":[{"type":"tool_result","tool_use_id":"call-1"}]}}`,
		`{"type":"user","sessionId":"session","message":{"content":[{"type":"tool_result","tool_use_id":"call-2"}]}}`,
		`{"type":"ai-title","sessionId":"session","aiTitle":"A title"}`,
		answerLine("second", 2, `[{"type":"text","text":"done"}]`),
	}
}

func TestTranscriptLogsReadWhatWasAdded(t *testing.T) {
	content := strings.Join(transcriptSample(), "\n") + "\n"
	since := time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)
	tests := map[string]struct {
		first  string
		second string
	}{
		"whole lines":             {first: strings.Join(transcriptSample()[:4], "\n") + "\n", second: content},
		"a line half written":     {first: content[:len(content)-40], second: content},
		"a last line without end": {first: strings.TrimSuffix(content, "\n"), second: content},
		"a shorter transcript":    {first: content + content, second: content},
		"another transcript":      {first: strings.Repeat("{}\n", 20), second: content},
		"nothing new":             {first: content, second: content},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			directory := t.TempDir()
			if err := os.MkdirAll(filepath.Join(directory, "project"), 0o755); err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(directory, "project", "session.jsonl")
			logs := &transcriptLogs{}
			for position, written := range []string{test.first, test.second} {
				if err := os.WriteFile(file, []byte(written), 0o644); err != nil {
					t.Fatal(err)
				}
				modifiedAt := since.Add(time.Duration(position+1) * time.Hour)
				if err := os.Chtimes(file, modifiedAt, modifiedAt); err != nil {
					t.Fatal(err)
				}
				logs.readTranscripts(directory, since)
			}
			reading := logs.readTranscripts(directory, since)
			if want := (&transcriptLogs{}).readTranscripts(directory, since); !reflect.DeepEqual(reading, want) {
				t.Fatalf("reading = %+v, want %+v", reading, want)
			}
			if len(reading.answers) != 2 || !reflect.DeepEqual(reading.answers[1].tools, []string{"Read", "Bash"}) {
				t.Fatalf("answers = %+v, want two, the second reading both tools", reading.answers)
			}
			if reading.titles["session"].text != "A title" {
				t.Fatalf("titles = %+v", reading.titles)
			}
		})
	}
}

func TestTranscriptLogsStartAtEachMoment(t *testing.T) {
	directory := t.TempDir()
	writeTranscript(t, directory, "project", "session", transcriptSample()...)
	logs := &transcriptLogs{}
	later := logs.readAnswers(directory, time.Date(2026, 12, 11, 15, 2, 0, 0, time.UTC))
	earlier := logs.readAnswers(directory, time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC))
	if len(later) != 1 || len(earlier) != 2 {
		t.Fatalf("answers = %d then %d, want 1 then 2", len(later), len(earlier))
	}
}
