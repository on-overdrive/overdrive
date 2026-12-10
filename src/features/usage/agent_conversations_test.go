package usage

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeLines(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "session.jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestReadCodexConversation(t *testing.T) {
	path := writeLines(t,
		`{"timestamp":"2026-12-10T09:00:00Z","type":"event_msg","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":1000,"cached_input_tokens":800},"model_context_window":272000}}}`,
		`{"timestamp":"2026-12-10T10:00:00Z","type":"event_msg","payload":{"type":"token_count","info":{"last_token_usage":{"input_tokens":91000,"cached_input_tokens":90000},"model_context_window":272000}}}`,
		`{"timestamp":"2026-12-10T10:00:01Z","type":"event_msg","payload":{"type":"token_count","info":null}}`,
		`{"timestamp":"2026-12-10T10:00:02Z","type":"response_item","payload":{"type":"message","role":"assistant"}}`,
	)

	conversation, found := ReadCodexConversation(path)

	if !found || conversation.ContextTokens != 91000 || conversation.ContextWindow != 272000 {
		t.Fatalf("conversation = %+v, found = %v", conversation, found)
	}
	if want := time.Date(2026, 12, 10, 10, 5, 0, 0, time.UTC); !conversation.CacheExpiresAt.Equal(want) {
		t.Fatalf("cache expires at %s, want %s", conversation.CacheExpiresAt, want)
	}
}

func TestReadPiConversation(t *testing.T) {
	path := writeLines(t,
		`{"type":"session","id":"session","timestamp":"2026-12-10T09:00:00Z"}`,
		`{"type":"message","timestamp":"2026-12-10T10:00:00Z","message":{"role":"assistant","usage":{"input":10,"output":50,"cacheRead":40000,"cacheWrite":2000}}}`,
		`{"type":"message","timestamp":"2026-12-10T10:00:05Z","message":{"role":"toolResult"}}`,
	)

	conversation, found := ReadPiConversation(path)

	if !found || conversation.ContextTokens != 42010 {
		t.Fatalf("conversation = %+v, found = %v", conversation, found)
	}
}

func TestReadOpenCodeConversation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "opencode.db")
	connection, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	statements := []string{
		`CREATE TABLE message (id TEXT PRIMARY KEY, session_id TEXT, time_created INTEGER, data TEXT)`,
		`CREATE TABLE part (id TEXT PRIMARY KEY, message_id TEXT, session_id TEXT, time_created INTEGER, data TEXT)`,
		`INSERT INTO message VALUES ('m1', 'session', 1, '{"role":"user"}')`,
		`INSERT INTO message VALUES ('m2', 'session', 2, '{"role":"assistant","time":{"completed":1765360800000},"tokens":{"input":5,"cache":{"read":99000,"write":400}}}')`,
		`INSERT INTO message VALUES ('m3', 'session', 3, '{"role":"assistant","time":{"completed":1765360900000},"tokens":{"input":0,"cache":{"read":0,"write":0}}}')`,
		`INSERT INTO part VALUES ('p1', 'm1', 'session', 1, '{"type":"text","text":"Add a cache"}')`,
		`INSERT INTO part VALUES ('p2', 'm2', 'session', 2, '{"type":"tool"}')`,
		`INSERT INTO part VALUES ('p3', 'm2', 'session', 3, '{"type":"text","text":"Done"}')`,
	}
	for _, statement := range statements {
		if _, err := connection.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}
	connection.Close()

	conversation, found := ReadOpenCodeConversation(path, "session")
	if !found || conversation.ContextTokens != 99405 {
		t.Fatalf("conversation = %+v, found = %v", conversation, found)
	}
	if want := time.UnixMilli(1765360800000).Add(agentCacheLifetime); !conversation.CacheExpiresAt.Equal(want) {
		t.Fatalf("cache expires at %s, want %s", conversation.CacheExpiresAt, want)
	}
	texts, found := OpenCodeDigestTexts(path, "session")
	if !found || len(texts) != 2 || texts[0] != [2]string{"user", "Add a cache"} || texts[1] != [2]string{"assistant", "Done"} {
		t.Fatalf("texts = %v", texts)
	}
	if _, found := ReadOpenCodeConversation(path, "unknown"); found {
		t.Fatal("an unknown session has no conversation")
	}
}
