package conversations

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestASummaryTellsAConversationApart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.jsonl")
	var summaries Summaries
	write := func(lines ...string) (Summary, bool) {
		t.Helper()
		if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		return summaries.Of("claude-code", path)
	}
	asked := `{"type":"user","uuid":"1","timestamp":"2026-12-23T10:00:00Z","message":{"role":"user","content":"Fix the login\nplease"}}`
	answered := `{"type":"assistant","uuid":"2","timestamp":"2026-12-23T10:05:00Z","message":{"role":"assistant","content":[{"type":"text","text":"Done"}]}}`
	askedAgain := `{"type":"user","uuid":"3","timestamp":"2026-12-23T11:00:00Z","message":{"role":"user","content":"Now the tests"}}`

	if _, found := summaries.Of("claude-code", path); found {
		t.Error("a missing transcript has a summary")
	}
	if _, found := write(`{"type":"mode","mode":"plan"}`); found {
		t.Error("a transcript without a message has a summary")
	}
	want := Summary{Title: "Fix the login", LastPrompt: "Fix the login", LastMessageAt: time.Date(2026, 12, 23, 10, 5, 0, 0, time.UTC)}
	if got, found := write(asked, answered); !found || got != want {
		t.Errorf("summary = %+v, want %+v", got, want)
	}
	want = Summary{Title: "Login repair", LastPrompt: "Now the tests", LastMessageAt: time.Date(2026, 12, 23, 11, 0, 0, 0, time.UTC)}
	if got, _ := write(asked, answered, `{"type":"ai-title","aiTitle":"Login repair"}`, askedAgain); got != want {
		t.Errorf("summary = %+v, want %+v", got, want)
	}
	if got, _ := write(asked, `{"type":"custom-title","customTitle":"Mine"}`, `{"type":"ai-title","aiTitle":"Login repair"}`); got.Title != "Mine" {
		t.Errorf("title = %q, want the one the user chose", got.Title)
	}
}
