package cli

import (
	"context"
	"slices"
	"testing"
	"time"
)

type recordedSandbox struct{ exit SandboxExit }

func (fake *recordedSandbox) Run(_ context.Context, exit SandboxExit) (SandboxResult, error) {
	fake.exit = exit
	return SandboxResult{}, nil
}

func TestSandboxRunKeepsTheQuotesOfTheCommand(t *testing.T) {
	cases := map[string][]string{
		"docker compose up | tail":   {"docker compose up | tail"},
		"git commit -m 'it'\\''s a'": {"git", "commit", "-m", "it's a"},
		"echo '' '$HOME'":            {"echo", "", "$HOME"},
	}
	for expected, words := range cases {
		fake := &recordedSandbox{}
		_, err := newCommands(Ports{Callers: trustingCallers{}, Sandbox: fake}).run(context.Background(), Invocation{
			Arguments:        append([]string{"sandbox", "run", "--reason", "tests", "--timeout", "5m", "--"}, words...),
			WorkingDirectory: "/work/api", TaskID: "task", AgentID: "agent",
		})
		if err != nil {
			t.Fatal(err)
		}
		if fake.exit != (SandboxExit{TaskID: "task", TerminalID: "agent", Command: expected, Directory: "/work/api", Reason: "tests", Timeout: 5 * time.Minute}) {
			t.Errorf("recorded %+v", fake.exit)
		}
	}
	if _, err := newCommands(Ports{Callers: trustingCallers{}, Sandbox: &recordedSandbox{}}).run(context.Background(), Invocation{Arguments: []string{"sandbox", "run"}}); err == nil {
		t.Error("ran without a command")
	}
}

func TestTheSandboxToolHandsTheCommandAsOneWord(t *testing.T) {
	command, err := commandForTool(toolSandboxRun, []byte(`{"command":"docker ps | wc -l","reason":"count","timeout_seconds":30}`))
	expected := []string{"sandbox", "run", "--reason", "count", "--timeout", "30s", "--", "docker ps | wc -l"}
	if err != nil || !slices.Equal(command, expected) {
		t.Fatalf("command = %q, %v", command, err)
	}
}
