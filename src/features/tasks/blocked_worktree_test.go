package tasks

import (
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// blockedTask creates a task opening origin/feature while another worktree
// holds feature, and waits for its creation to fail.
func blockedTask(t *testing.T, environment testEnvironment, holder string) domain.Task {
	t.Helper()
	environment.worktrees.checkedOut = map[string]string{"feature": holder}
	environment.worktrees.failure = failures.New(failures.KindConflict, "feature is already checked out in another worktree")
	task, err := environment.orchestrator.Create(CreateRequest{
		ProjectID: "project", Title: "feature", ProviderIdentifier: "claude-code", StartPoint: StartPoint{Kind: "existingBranch", Value: "origin/feature"}, WithoutAgent: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		found, err := environment.repository.Find(task.ID)
		return err == nil && found.Status == domain.TaskStatusFailed && found.Branch == "feature"
	})
	environment.worktrees.failure = nil
	return task
}

func TestATaskBlockedByAnotherWorktreeReopensIt(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	holder := t.TempDir()
	task := blockedTask(t, environment, holder)

	blocking, err := environment.orchestrator.BlockingWorktreeOf(task.ID)
	if err != nil || blocking == nil || blocking.Path != holder || blocking.TaskID != "" {
		t.Fatalf("blocking = %+v, %v", blocking, err)
	}
	reopened, err := environment.orchestrator.ReopenWorktree(task.ID)
	if err != nil || reopened != task.ID {
		t.Fatalf("ReopenWorktree = %q, %v", reopened, err)
	}
	found, err := environment.repository.Find(task.ID)
	if err != nil || found.WorktreePath != holder || found.Status != domain.TaskStatusIdle {
		t.Fatalf("task = %+v, %v", found, err)
	}
	if blocking, _ := environment.orchestrator.BlockingWorktreeOf(task.ID); blocking != nil {
		t.Fatal("a task with its worktree is blocked by nothing")
	}
}

func TestReopeningTheWorktreeOfAnotherTaskKeepsThatTask(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	holder := t.TempDir()
	task := blockedTask(t, environment, holder)
	other := domain.Task{ID: "other", ProjectID: "project", Kind: domain.TaskKindWorktree, Title: "Feature", Branch: "feature",
		WorktreePath: holder, Status: domain.TaskStatusIdle, CreatedAt: task.CreatedAt, UpdatedAt: task.UpdatedAt}
	if err := environment.repository.Save(other); err != nil {
		t.Fatal(err)
	}

	if err := environment.orchestrator.RemoveBlockingWorktree(task.ID, true); !failures.Is(err, failures.KindConflict) {
		t.Fatalf("the worktree of another task was going to be removed: %v", err)
	}
	reopened, err := environment.orchestrator.ReopenWorktree(task.ID)
	if err != nil || reopened != other.ID {
		t.Fatalf("ReopenWorktree = %q, %v", reopened, err)
	}
	if _, err := environment.repository.Find(task.ID); err == nil {
		t.Fatal("the blocked task must go")
	}
}

func TestRemovingTheBlockingWorktreeCreatesTheTaskAgain(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	holder := t.TempDir()
	task := blockedTask(t, environment, holder)

	if err := environment.orchestrator.RemoveBlockingWorktree(task.ID, false); err != nil {
		t.Fatal(err)
	}
	waitFor(t, func() bool {
		found, err := environment.repository.Find(task.ID)
		return err == nil && found.Status == domain.TaskStatusIdle && found.WorktreePath != ""
	})
	removed := environment.worktrees.removed
	if len(removed) != 1 || removed[0].WorktreePath != holder || removed[0].Force || removed[0].DeleteBranch {
		t.Fatalf("removed = %+v", removed)
	}
	created := environment.worktrees.created
	if last := created[len(created)-1]; last.StartPoint != (StartPoint{Kind: "existingBranch", Value: "feature"}) {
		t.Fatalf("created again from %+v", last.StartPoint)
	}
}
