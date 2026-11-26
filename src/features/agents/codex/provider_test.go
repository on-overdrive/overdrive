package codex

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gouvern-ai/gouvern-ai/src/features/agents"
)

func TestLaunchSetsTheNotifyProgram(t *testing.T) {
	launch, _ := New().Launch(agents.LaunchRequest{HookExecutable: `/opt/gouvern-ai`, ContextFile: "/work/.gouvern-ai/context.md"})

	expected := []string{"codex", "-c", `notify=["/opt/gouvern-ai","hook","turnCompleted"]`, agents.ContextPrompt("/work/.gouvern-ai/context.md")}
	if strings.Join(launch.Arguments, "\n") != strings.Join(expected, "\n") {
		t.Fatalf("arguments = %q, want %q", launch.Arguments, expected)
	}
}

func TestFindSessionReadsBothMetadataFormats(t *testing.T) {
	sessions := t.TempDir()
	day := filepath.Join(sessions, "2026", "11", "26")
	if err := os.MkdirAll(day, 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name string, firstLine string) {
		if err := os.WriteFile(filepath.Join(day, name), []byte(firstLine+"\n{}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("rollout-a.jsonl", `{"type":"session_meta","payload":{"id":"new-format","cwd":"/work/task"}}`)
	write("rollout-b.jsonl", `{"id":"other-directory","cwd":"/work/other"}`)

	identifier, err := findSession(sessions, "/work/task", time.Now().Add(-time.Minute))
	if err != nil || identifier != "new-format" {
		t.Fatalf("findSession() = %q, %v, want new-format", identifier, err)
	}

	if _, err := findSession(sessions, "/work/task", time.Now().Add(time.Hour)); err != agents.ErrSessionUnknown {
		t.Fatalf("findSession() with a later start = %v, want ErrSessionUnknown", err)
	}
}
