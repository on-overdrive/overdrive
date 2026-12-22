package conversations

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

func TestShellTrackingFollowsCommandsMovedToTheBackground(t *testing.T) {
	path := filepath.Join(t.TempDir(), "transcript.jsonl")
	transcript := `{"type":"assistant","uuid":"a1","timestamp":"2026-12-11T10:01:00Z","message":{"role":"assistant","content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"go test ./..."}},{"type":"tool_use","id":"t2","name":"Bash","input":{"command":"for i in 1 2 3; do sleep 30; done"}},{"type":"tool_use","id":"t3","name":"Bash","input":{"command":"npm run dev"}}]}}
{"type":"user","uuid":"u1","timestamp":"2026-12-11T10:01:01Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","content":"ok"}]}}
{"type":"user","uuid":"u2","timestamp":"2026-12-11T10:02:00Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t2","content":"Command was moved to the background (ID: b2) so that a message that arrived while it was running can reach you; it was not interrupted. Output is being written to: /tmp/b2.output. You will be notified when it completes."}]}}
{"type":"user","uuid":"u3","timestamp":"2026-12-11T10:02:00Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t3","content":"Command was manually backgrounded by user with ID: b3. Output is being written to: /tmp/b3.output"}]}}
`
	if err := os.WriteFile(path, []byte(transcript), 0o600); err != nil {
		t.Fatal(err)
	}
	tracking := newShellTracking("task", domain.AgentSession{ID: "s1", StartedAt: time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)}, path)
	if err := tracking.readAdded(); err != nil {
		t.Fatal(err)
	}
	if len(tracking.shells) != 2 || len(tracking.starting) != 0 {
		t.Fatalf("shells = %+v, starting = %+v", tracking.shells, tracking.starting)
	}
	if shell := tracking.shells[0]; shell.ID != "b2" || shell.script != "for i in 1 2 3; do sleep 30; done" || shell.outputPath != "/tmp/b2.output" {
		t.Fatalf("shell = %+v", shell)
	}
	if shell := tracking.shells[1]; shell.ID != "b3" || shell.script != "npm run dev" {
		t.Fatalf("shell = %+v", shell)
	}
}

func TestShellTrackingFollowsBackgroundCommands(t *testing.T) {
	path := filepath.Join(t.TempDir(), "transcript.jsonl")
	write := func(content string) {
		file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if _, err := file.WriteString(content); err != nil {
			t.Fatal(err)
		}
	}
	started := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	tracking := newShellTracking("task", domain.AgentSession{ID: "s1", StartedAt: started}, path)
	read := func() []domain.BackgroundShell {
		if err := tracking.readAdded(); err != nil {
			t.Fatal(err)
		}
		return tracking.running()
	}

	write(`{"type":"assistant","uuid":"a0","timestamp":"2026-12-11T09:00:00Z","message":{"role":"assistant","content":[{"type":"tool_use","id":"old","name":"Bash","input":{"command":"npm run dev","run_in_background":true}}]}}
{"type":"user","uuid":"u0","timestamp":"2026-12-11T09:00:01Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"old","content":"Command running in background with ID: b0. Output is being written to: /tmp/b0.output"}]}}
{"type":"assistant","uuid":"a1","timestamp":"2026-12-11T10:01:00Z","message":{"role":"assistant","content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"npm run dev\nmore","description":"Start the server","run_in_background":true}},{"type":"tool_use","id":"t2","name":"Bash","input":{"command":"go build ./...","run_in_background":true}}]}}
{"type":"user","uuid":"u1","timestamp":"2026-12-11T10:01:01Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","content":"Command running in background with ID: b1. Output is being written to: /tmp/b1.output"}]}}
{"type":"user","uuid":"u2","timestamp":"2026-12-11T10:01:01Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t2","content":"Command running in background with ID: b2."}]}}
`)
	if shells := read(); len(shells) != 2 || shells[0] != (domain.BackgroundShell{ID: "b1", Command: "Start the server"}) || shells[1].Command != "go build ./..." {
		t.Fatalf("shells = %+v", shells)
	}

	if shell := tracking.shells[0]; shell.script != "npm run dev\nmore" || shell.outputPath != "/tmp/b1.output" || shell.startedAt != "2026-12-11T10:01:00Z" {
		t.Fatalf("shell = %+v", shell)
	}

	// A line still being written waits for its end.
	write(`{"type":"user","uuid":"n1","timestamp":"2026-12-11T10:02:00Z","message":{"role":"user","content":"<task-notification>\n<task-id>b2</task-id>\n<status>completed</status>\n</task-notification>"}}`)
	if shells := read(); len(shells) != 2 {
		t.Fatalf("shells = %+v", shells)
	}
	write("\n" + `{"type":"assistant","uuid":"a2","timestamp":"2026-12-11T10:03:00Z","message":{"role":"assistant","content":[{"type":"tool_use","id":"t3","name":"TaskStop","input":{"task_id":"b1"}}]}}
`)
	if shells := read(); len(shells) != 0 {
		t.Fatalf("shells = %+v", shells)
	}
}
