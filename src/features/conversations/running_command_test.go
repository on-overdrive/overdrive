package conversations

import (
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

type fakeRunningCommands []string

func (commands fakeRunningCommands) RunningShellCommands(string, string) []string { return commands }

type oneSession struct{}

func (oneSession) LatestSession(string, string) (domain.AgentSession, bool, error) {
	return domain.AgentSession{ProviderIdentifier: "claude-code", ProviderSessionIdentifier: "s1"}, true, nil
}

func TestRunningCommandLeavesOutTheBackground(t *testing.T) {
	service := NewService(oneSession{}, fakeTranscripts{}, &recordingTerminal{}, fakeWorktrees{}, nil)
	terminalID := domain.AgentTerminalID("task")
	expect := func(want string) {
		t.Helper()
		if command, err := service.RunningCommand("task", terminalID); err != nil || command != want {
			t.Fatalf("RunningCommand = %q, %v, want %q", command, err, want)
		}
	}
	expect("")
	service.shells[terminalID] = &shellTracking{shells: []trackedShell{{script: "npm start"}}}
	UseRunningCommands(service, fakeRunningCommands{"npm start"})
	expect("")
	UseRunningCommands(service, fakeRunningCommands{"npm start", "bash snap.sh"})
	expect("bash snap.sh")
	if _, err := service.RunningCommand("task", "another"); err == nil {
		t.Fatal("a terminal without an agent was accepted")
	}
}
