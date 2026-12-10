package usage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

func assistantLine(at string, oneHour int, fiveMinutes int) string {
	return fmt.Sprintf(`{"type":"assistant","timestamp":%q,"message":{"model":"claude-opus-5-5","usage":{"cache_creation":{"ephemeral_1h_input_tokens":%d,"ephemeral_5m_input_tokens":%d}}}}`, at, oneHour, fiveMinutes)
}

func writeTranscript(t *testing.T, projectsDirectory string, folder string, session string, lines ...string) {
	t.Helper()
	directory := filepath.Join(projectsDirectory, folder)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, session+".jsonl"), []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestPromptCaches(t *testing.T) {
	now, _ := time.Parse(time.RFC3339, "2026-11-28T10:10:00Z")
	cases := []struct {
		name     string
		lines    []string
		lifetime int
		warm     bool
	}{
		{
			name:     "a one hour cache written at the last request",
			lines:    []string{assistantLine("2026-11-28T10:00:00Z", 1200, 0)},
			lifetime: 60, warm: true,
		},
		{
			name:  "a five minute cache gone cold",
			lines: []string{assistantLine("2026-11-28T10:00:00Z", 0, 1200)},
			warm:  false,
		},
		{
			name: "a read-only request keeps the lifetime of the earlier write",
			lines: []string{
				assistantLine("2026-11-28T09:30:00Z", 800, 0),
				`{"type":"user","timestamp":"2026-11-28T10:00:00Z"}`,
				assistantLine("2026-11-28T10:05:00Z", 0, 0),
			},
			lifetime: 60, warm: true,
		},
		{
			name: "an error Claude Code wrote itself is no request",
			lines: []string{
				assistantLine("2026-11-28T10:01:00Z", 0, 900),
				`{"type":"assistant","timestamp":"2026-11-28T10:09:00Z","message":{"model":"<synthetic>","usage":{"cache_creation":{"ephemeral_1h_input_tokens":0,"ephemeral_5m_input_tokens":0}}}}`,
			},
			warm: false,
		},
		{
			name: "a subagent request does not warm the conversation",
			lines: []string{
				assistantLine("2026-11-28T10:00:00Z", 0, 900),
				`{"type":"assistant","timestamp":"2026-11-28T10:09:00Z","isSidechain":true,"message":{"model":"claude-opus-5-5","usage":{"cache_creation":{"ephemeral_1h_input_tokens":0,"ephemeral_5m_input_tokens":500}}}}`,
			},
			warm: false,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			projectsDirectory := t.TempDir()
			writeTranscript(t, projectsDirectory, "-work-api", "session-a", testCase.lines...)
			sessions := []domain.AgentSession{
				{TaskID: "task", TerminalID: "agent-1", ProviderSessionIdentifier: "session-a"},
				{TaskID: "task", TerminalID: "agent-2", ProviderSessionIdentifier: "without-transcript"},
			}
			caches := promptCaches(projectsDirectory, sessions, now)
			if !testCase.warm {
				if len(caches) != 0 {
					t.Errorf("caches = %+v; want none", caches)
				}
				return
			}
			if len(caches) != 1 || caches[0].LifetimeMinutes != testCase.lifetime || caches[0].TerminalID != "agent-1" || !caches[0].Running {
				t.Fatalf("caches = %+v; want one of %d minutes for agent-1", caches, testCase.lifetime)
			}
		})
	}
}

func TestEachAgentFollowsItsOwnSession(t *testing.T) {
	now, _ := time.Parse(time.RFC3339, "2026-11-28T10:10:00Z")
	projectsDirectory := t.TempDir()
	// Two agents in one worktree, and a session Overdrive did not start.
	writeTranscript(t, projectsDirectory, "-work-api", "first", assistantLine("2026-11-28T10:08:00Z", 0, 900))
	writeTranscript(t, projectsDirectory, "-work-api", "second", assistantLine("2026-11-28T09:30:00Z", 900, 0))
	writeTranscript(t, projectsDirectory, "-work-api", "outside", assistantLine("2026-11-28T10:09:00Z", 900, 0))
	ended := now.Add(-time.Minute)
	sessions := []domain.AgentSession{
		{TaskID: "task", TerminalID: "agent-1", ProviderSessionIdentifier: "first"},
		{TaskID: "task", TerminalID: "agent-2", ProviderSessionIdentifier: "second", EndedAt: &ended},
		// An earlier session of the first terminal, which a later one replaced.
		{TaskID: "task", TerminalID: "agent-1", ProviderSessionIdentifier: "outside", EndedAt: &ended},
	}

	caches := promptCaches(projectsDirectory, sessions, now)
	got := map[string]string{}
	for _, cache := range caches {
		got[cache.TerminalID] = fmt.Sprintf("%s %d %v", cache.ExpiresAt.Format("15:04"), cache.LifetimeMinutes, cache.Running)
	}
	want := map[string]string{"agent-1": "10:13 5 true", "agent-2": "10:30 60 false"}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("caches = %v; want %v", got, want)
	}
}

func TestATranscriptIsFoundOnlyByASessionIdentifier(t *testing.T) {
	projectsDirectory := t.TempDir()
	writeTranscript(t, projectsDirectory, "-work-api", "session", assistantLine("2026-11-28T10:00:00Z", 0, 1))
	if transcriptOf(projectsDirectory, "../-work-api/session") != "" || transcriptOf(projectsDirectory, "") != "" {
		t.Error("a path was accepted as a session identifier")
	}
	if transcriptOf(projectsDirectory, "session") == "" {
		t.Error("the transcript of the session was not found")
	}
}

func TestReadConversationGivesTheContextOfTheLatestRequest(t *testing.T) {
	projectsDirectory := t.TempDir()
	writeTranscript(t, projectsDirectory, "-work", "session",
		`{"type":"assistant","timestamp":"2026-11-28T09:00:00Z","message":{"model":"claude-opus-5-5","usage":{"input_tokens":10,"cache_read_input_tokens":1000,"cache_creation_input_tokens":0,"cache_creation":{"ephemeral_1h_input_tokens":0,"ephemeral_5m_input_tokens":0}}}}`,
		`{"type":"assistant","timestamp":"2026-11-28T10:00:00Z","message":{"model":"claude-opus-5-5","usage":{"input_tokens":5,"cache_read_input_tokens":120000,"cache_creation_input_tokens":3000,"cache_creation":{"ephemeral_1h_input_tokens":0,"ephemeral_5m_input_tokens":3000}}}}`,
		`{"type":"assistant","timestamp":"2026-11-28T10:01:00Z","isSidechain":true,"message":{"model":"claude-haiku-5-5","usage":{"input_tokens":50,"cache_read_input_tokens":0,"cache_creation_input_tokens":0}}}`,
	)

	conversation, found := ReadConversation(projectsDirectory, "session")

	if !found {
		t.Fatal("conversation not found")
	}
	if conversation.ContextTokens != 123005 {
		t.Fatalf("context tokens = %d, want 123005", conversation.ContextTokens)
	}
	if want, _ := time.Parse(time.RFC3339, "2026-11-28T10:05:00Z"); !conversation.CacheExpiresAt.Equal(want) {
		t.Fatalf("cache expires at %s, want %s", conversation.CacheExpiresAt, want)
	}
	if _, found := ReadConversation(projectsDirectory, "unknown"); found {
		t.Fatal("an unknown session has no conversation")
	}
}
