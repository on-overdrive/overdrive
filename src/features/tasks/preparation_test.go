package tasks

import (
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

// stopPreparing closes the preparation, and returns a channel closed once it
// ended.
func stopPreparing(orchestrator *Orchestrator) <-chan struct{} {
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		orchestrator.StopPreparing()
	}()
	<-orchestrator.closing
	return ended
}

func waitForEnd(t *testing.T, ended <-chan struct{}) {
	t.Helper()
	select {
	case <-ended:
	case <-time.After(closingLimit / 2):
		t.Fatal("the preparation does not end")
	}
}

func TestClosingWaitsForTheWorktreeBeingCreated(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{Worktree: domain.WorktreeConfiguration{SetupScript: "npm install"}})
	creating := make(chan struct{})
	environment.worktrees.creating = creating
	task, err := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Fix login", ProviderIdentifier: "claude-code"})
	if err != nil {
		t.Fatal(err)
	}
	<-creating
	ended := stopPreparing(environment.orchestrator)
	select {
	case <-ended:
		t.Fatal("it closed while git wrote the worktree")
	default:
	}
	<-creating
	waitForEnd(t, ended)

	saved, err := environment.repository.Find(task.ID)
	if err != nil || saved.WorktreePath == "" || saved.Branch != "task-branch" {
		t.Errorf("the worktree is lost: %+v, %v", saved, err)
	}
	if started := environment.terminals.startedTerminals(); len(started) != 0 {
		t.Errorf("it started %+v while closing", started)
	}
	if err := environment.orchestrator.RecoverAfterRestart(); err != nil {
		t.Fatal(err)
	}
	if saved, err = environment.repository.Find(task.ID); err != nil || saved.Status != domain.TaskStatusFailed {
		t.Errorf("at the next start, the task is %s, %v", saved.Status, err)
	}
}

func TestClosingDoesNotWaitForASetupScript(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{Worktree: domain.WorktreeConfiguration{SetupScript: "npm install"}})
	environment.terminals.endless = true
	task, err := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Fix login", ProviderIdentifier: "claude-code"})
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool { return environment.terminals.IsRunning(domain.SetupTerminalID(task.ID)) })
	waitForEnd(t, stopPreparing(environment.orchestrator))
	if environment.terminals.IsRunning(domain.AgentTerminalID(task.ID)) {
		t.Error("it started the agent while closing")
	}
}

func TestNothingIsPreparedOnceClosed(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	environment.orchestrator.StopPreparing()
	// Twice is as once.
	environment.orchestrator.StopPreparing()
	if _, err := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Fix login", ProviderIdentifier: "claude-code"}); err != nil {
		t.Fatal(err)
	}
	environment.orchestrator.preparing.Wait()
	if len(environment.worktrees.created) != 0 {
		t.Errorf("created %+v", environment.worktrees.created)
	}
}
