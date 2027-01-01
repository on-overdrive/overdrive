package bots

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTheLastMessageDatesATranscript(t *testing.T) {
	said := time.Date(2026, 12, 19, 21, 14, 19, 0, time.UTC)
	written := said.Add(11 * time.Hour)
	const message = `{"type":"assistant","timestamp":"2026-12-19T21:14:19Z","message":{"content":[]}}`
	tests := map[string]struct {
		lines []string
		want  time.Time
	}{
		"a resumed conversation":          {lines: []string{message, `{"type":"permission-mode","permissionMode":"auto"}`, `{"type":"session-owner"}`}, want: said},
		"a dated line that is no message": {lines: []string{message, `{"type":"system","timestamp":"2026-12-20T08:10:42Z"}`}, want: said},
		"a message of Claude Code itself": {lines: []string{message, `{"type":"user","isMeta":true,"timestamp":"2026-12-20T08:10:42Z"}`}, want: said},
		"a long line after the message":   {lines: []string{message, `{"type":"api-request-blob","message":"` + strings.Repeat("a", 3*firstTailSize) + `"}`}, want: said},
		"a message of Codex":              {lines: []string{`{"type":"response_item","timestamp":"2026-12-19T21:14:19Z","payload":{}}`, `{"type":"turn_context","timestamp":"2026-12-20T08:10:42Z"}`}, want: said},
		"a message of Pi":                 {lines: []string{`{"type":"message","timestamp":"2026-12-19T21:14:19.000Z"}`, `{"type":"model_change","timestamp":"2026-12-20T08:10:42Z"}`}, want: said},
		"no message":                      {lines: []string{`{"type":"session-owner"}`, "not JSON"}, want: written},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "session.jsonl")
			writeDated(t, path, written, test.lines...)
			if at, found := (&messageTimes{}).lastOf(path); !found || !at.Equal(test.want) {
				t.Fatalf("last message = %s, %t, want %s", at, found, test.want)
			}
		})
	}
}

func TestANewMessageDatesTheTranscriptAgain(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.jsonl")
	times := &messageTimes{}
	if _, found := times.lastOf(path); found {
		t.Fatal("a missing transcript has a date")
	}
	first := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	for _, at := range []time.Time{first, first.Add(time.Hour)} {
		writeDated(t, path, at.Add(time.Minute), `{"type":"user","timestamp":"`+at.Format(time.RFC3339)+`"}`)
		if last, _ := times.lastOf(path); !last.Equal(at) {
			t.Fatalf("last message = %s, want %s", last, at)
		}
	}
}

func TestTheFirstMessageDatesTheStartOfATranscript(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.jsonl")
	times := &messageTimes{}
	said := time.Date(2026, 12, 12, 20, 0, 0, 0, time.UTC)
	writeDated(t, path, said, `{"type":"system","timestamp":"2026-12-12T19:00:00Z"}`)
	if _, found := times.firstOf(path); found {
		t.Fatal("a transcript without a message has a start")
	}
	writeDated(t, path, said.Add(time.Hour),
		`{"type":"system","timestamp":"2026-12-12T19:00:00Z"}`,
		`{"type":"user","timestamp":"2026-12-12T20:00:00Z"}`,
		`{"type":"assistant","timestamp":"2026-12-12T21:00:00Z"}`)
	if at, found := times.firstOf(path); !found || !at.Equal(said) {
		t.Fatalf("first message = %s, %t, want %s", at, found, said)
	}
}

func writeDated(t *testing.T, path string, modifiedAt time.Time, lines ...string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, modifiedAt, modifiedAt); err != nil {
		t.Fatal(err)
	}
}
