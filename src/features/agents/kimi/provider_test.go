package kimi

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/features/agents"
)

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestLaunchGivesTheContextThroughAnAgentFile(t *testing.T) {
	worktree := t.TempDir()
	contextFile := filepath.Join(worktree, ".overdrive", "context.md")
	writeFile(t, contextFile, "Be careful.")

	launch, err := New().Launch(agents.LaunchRequest{
		WorkingDirectory: worktree,
		ContextFile:      contextFile,
		ExtraArguments:   []string{"--plan"},
	})
	if err != nil {
		t.Fatal(err)
	}
	agentPath := filepath.Join(worktree, AgentRelativePath)
	if want := "kimi|--agent-file|" + agentPath + "|--plan"; strings.Join(launch.Arguments, "|") != want {
		t.Fatalf("arguments = %q, want %q", launch.Arguments, want)
	}
	if len(launch.Files) != 1 || launch.Files[0].Path != agentPath {
		t.Fatalf("files = %+v", launch.Files)
	}
	for _, expected := range []string{"---\nname: overdrive\ndescription: ", "${base_prompt}", contextFile} {
		if !strings.Contains(launch.Files[0].Content, expected) {
			t.Errorf("the agent file lacks %q:\n%s", expected, launch.Files[0].Content)
		}
	}
}

func TestLaunchPassesNoAgentFile(t *testing.T) {
	contextFile := filepath.Join(t.TempDir(), "context.md")
	writeFile(t, contextFile, "Be careful.")
	cases := map[string]struct {
		contextFile string
		extra       []string
		want        string
	}{
		"without a context":       {want: "kimi"},
		"with a missing context":  {contextFile: "/missing/context.md", want: "kimi"},
		"when the user chose one": {contextFile: contextFile, extra: []string{"--agent", "reviewer"}, want: "kimi --agent reviewer"},
		"when the user wrote one": {contextFile: contextFile, extra: []string{"--agent-file=mine.md"}, want: "kimi --agent-file=mine.md"},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			launch, _ := New().Launch(agents.LaunchRequest{WorkingDirectory: "/work", ContextFile: test.contextFile, ExtraArguments: test.extra})
			if strings.Join(launch.Arguments, " ") != test.want || len(launch.Files) != 0 {
				t.Fatalf("launch = %+v, want %q", launch, test.want)
			}
		})
	}
}

func TestResume(t *testing.T) {
	cases := map[string]struct {
		session string
		extra   []string
		want    string
	}{
		"a known session":            {session: "session_1", extra: []string{"--auto"}, want: "kimi --session session_1 --auto"},
		"the last session":           {want: "kimi --continue"},
		"without the chosen agent":   {session: "session_1", extra: []string{"--agent", "reviewer", "--plan"}, want: "kimi --session session_1 --plan"},
		"without an inline agent":    {session: "session_1", extra: []string{"--agent-file=mine.md", "--plan"}, want: "kimi --session session_1 --plan"},
		"with an agent lacking name": {session: "session_1", extra: []string{"--agent"}, want: "kimi --session session_1"},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			launch, _ := New().Resume(agents.LaunchRequest{ExtraArguments: test.extra}, test.session)
			if strings.Join(launch.Arguments, " ") != test.want || launch.SessionIdentifier != test.session {
				t.Fatalf("launch = %+v, want %q", launch, test.want)
			}
		})
	}
}

func TestDiscoverSessionFiltersByDirectoryAndTime(t *testing.T) {
	data, worktree := t.TempDir(), t.TempDir()
	provider := &Provider{dataDirectory: data}
	startedAt := time.Now().Add(-time.Minute)

	if _, err := provider.DiscoverSession(context.Background(), worktree, startedAt); !errors.Is(err, agents.ErrSessionUnknown) {
		t.Fatalf("without an index, error = %v", err)
	}

	index := ""
	for _, session := range []struct {
		identifier string
		directory  string
		writtenAt  time.Time
	}{
		{"session_new", worktree, startedAt.Add(time.Second)},
		{"session_old", worktree, startedAt.Add(-time.Hour)},
		{"session_elsewhere", t.TempDir(), startedAt.Add(time.Second)},
	} {
		directory := filepath.Join(data, "sessions", "bucket", session.identifier)
		state := filepath.Join(directory, sessionStateName)
		writeFile(t, state, "{}")
		if err := os.Chtimes(state, session.writtenAt, session.writtenAt); err != nil {
			t.Fatal(err)
		}
		line, _ := json.Marshal(indexedSession{SessionID: session.identifier, SessionDirectory: directory, WorkingDirectory: session.directory})
		index += string(line) + "\n"
	}
	writeFile(t, filepath.Join(data, sessionIndexName), index+`{"sessionId":"cut`)

	identifier, err := provider.DiscoverSession(context.Background(), worktree, startedAt)
	if err != nil || identifier != "session_new" {
		t.Fatalf("DiscoverSession() = %q, %v, want session_new", identifier, err)
	}
}
