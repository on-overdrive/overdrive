package tasks

import (
	"testing"
	"time"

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

func TestTransferToAnotherWorktree(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	orchestrator := environment.orchestrator
	task, err := orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Cart", ProviderIdentifier: "claude-code"})
	if err != nil {
		t.Fatal(err)
	}
	source := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool { return len(orchestrator.runningAgentsOf(task.ID)) == 1 })
	task, err = environment.repository.Find(task.ID)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for _, other := range []domain.Task{
		{ID: "ready", ProjectID: "project", Kind: domain.TaskKindWorktree, Title: "Checkout", Branch: "checkout", WorktreePath: t.TempDir(), Status: domain.TaskStatusIdle, CreatedAt: now, UpdatedAt: now},
		{ID: "creating", ProjectID: "project", Kind: domain.TaskKindWorktree, Title: "New", Branch: "new", Status: domain.TaskStatusCreating, CreatedAt: now, UpdatedAt: now},
	} {
		if err := environment.repository.Save(other); err != nil {
			t.Fatal(err)
		}
	}
	request := func(destinationID string) TransferRequest {
		return TransferRequest{
			TaskID: task.ID, SessionID: environment.sessions.all()[0].ID, DestinationTaskID: destinationID,
			TerminalID: domain.AgentTerminalID(destinationID), ProviderIdentifier: "codex",
		}
	}

	refuse := func(reason string, request TransferRequest) {
		t.Helper()
		if err := orchestrator.Transfer(request); err == nil || !environment.terminals.IsRunning(source) {
			t.Fatalf("%s must be refused before the running agent stops, got %v", reason, err)
		}
	}
	refuse("a worktree that is not ready", request("creating"))
	refuse("an unknown task", request("unknown"))
	foreign := request("ready")
	foreign.TerminalID = source + ":second"
	refuse("a terminal of another task than the destination", foreign)
	environment.worktrees.missing = true
	refuse("a missing worktree", request("ready"))
	environment.worktrees.missing = false

	if err := orchestrator.Transfer(request("ready")); err != nil {
		t.Fatal(err)
	}
	if environment.terminals.IsRunning(source) || !environment.terminals.IsRunning(domain.AgentTerminalID("ready")) {
		t.Fatal("the new agent must replace the previous one, in the other worktree")
	}
	destination, _ := environment.repository.Find("ready")
	contexts := orchestrator.dependencies.Contexts.(*fakeContexts)
	if len(contexts.handoffs) != 1 || contexts.handoffFolders[0] != destination.WorktreePath {
		t.Fatalf("the handoff must be in the other worktree only, got %v", contexts.handoffFolders)
	}
	if handoff := contexts.handoffs[0]; handoff.PreviousWorktree != task.WorktreePath || handoff.PreviousBranch != task.Branch {
		t.Fatalf("the handoff must tell where the changes are, got %+v", handoff)
	}
}

func TestTransferStaysInTheProject(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	source := domain.Task{ID: "cart", ProjectID: "another-project"}
	destination := domain.Task{ID: "ready", ProjectID: "project", Kind: domain.TaskKindWorktree, WorktreePath: t.TempDir(), CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := environment.repository.Save(destination); err != nil {
		t.Fatal(err)
	}
	if _, err := environment.orchestrator.transferDestination(source, "ready"); err == nil {
		t.Fatal("a worktree of another project must be refused")
	}
}
