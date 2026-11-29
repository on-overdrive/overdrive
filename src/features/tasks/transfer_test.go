package tasks

import (
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

func TestTransferStopsTheAgentAndStartsTheOtherOne(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task, err := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Fix", ProviderIdentifier: "claude-code"})
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return len(environment.terminals.startedTerminals()) == 1 })
	source := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool { return len(environment.orchestrator.runningAgentsOf(task.ID)) == 1 })
	environment.sessions.mutex.Lock()
	sessionID := environment.sessions.sessions[0].ID
	environment.sessions.mutex.Unlock()

	request := TransferRequest{TaskID: task.ID, SessionID: sessionID, TerminalID: source + ":second", ProviderIdentifier: "silent"}
	if err := environment.orchestrator.Transfer(request); err == nil || !environment.terminals.IsRunning(source) {
		t.Fatal("an agent without prompt must be refused before the running one stops")
	}

	request.ProviderIdentifier = "codex"
	if err := environment.orchestrator.Transfer(request); err != nil {
		t.Fatal(err)
	}
	if environment.terminals.IsRunning(source) || !environment.terminals.IsRunning(request.TerminalID) {
		t.Fatal("the new agent must replace the previous one")
	}
}
