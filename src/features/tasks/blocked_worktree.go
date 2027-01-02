package tasks

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// BlockingWorktree is the worktree holding the branch of a task whose own
// worktree could not be created, as one left by another tool or a deleted task.
type BlockingWorktree struct {
	Path string `json:"path"`
	// TaskID is the task already working there, empty when none does.
	TaskID string `json:"taskId"`
	// Risks are what removing it would lose.
	Risks RemovalRisks `json:"risks"`
}

// noteBlockedBranch keeps on a task the branch another worktree holds, when
// that is why its own could not be created, so the user can reopen or remove
// that worktree.
func (orchestrator *Orchestrator) noteBlockedBranch(ctx context.Context, task domain.Task, project domain.Project, startPoint StartPoint, err error) {
	if startPoint.Kind != "existingBranch" || !failures.Is(err, failures.KindConflict) {
		return
	}
	branch := strings.TrimSpace(startPoint.Value)
	candidates := []string{branch}
	// origin/feature is checked out as feature.
	if _, local, found := strings.Cut(branch, "/"); found {
		candidates = append(candidates, local)
	}
	for _, candidate := range candidates {
		path, err := orchestrator.dependencies.Worktrees.CheckedOutAt(ctx, project.Path, candidate)
		if err == nil && path != "" {
			task.Branch = candidate
			task.UpdatedAt = time.Now()
			if orchestrator.dependencies.Repository.Save(task) == nil {
				orchestrator.publishTask(task)
			}
			return
		}
	}
}

// BlockingWorktreeOf returns the worktree holding the branch of a task that
// has no worktree of its own; nothing when no worktree holds it.
func (orchestrator *Orchestrator) BlockingWorktreeOf(taskID string) (*BlockingWorktree, error) {
	task, project, path, err := orchestrator.blockingPath(taskID)
	if err != nil || path == "" {
		return nil, err
	}
	blocking := &BlockingWorktree{Path: path, TaskID: orchestrator.taskWorkingIn(path, task.ID)}
	removal := orchestrator.removalOf(task, project)
	removal.WorktreePath = path
	blocking.Risks = orchestrator.dependencies.Worktrees.RemovalRisks(context.Background(), removal)
	return blocking, nil
}

// ReopenWorktree lets a task without a worktree work in the one holding its
// branch. When another task works there already, that task is kept and this
// one goes. It returns the task working in the worktree.
func (orchestrator *Orchestrator) ReopenWorktree(taskID string) (string, error) {
	unlock := orchestrator.lockTask(taskID)
	defer unlock()
	task, project, path, err := orchestrator.blockingPath(taskID)
	if err != nil {
		return "", err
	}
	if path == "" {
		return "", failures.New(failures.KindNotFound, "no worktree holds the branch "+task.Branch+" any longer")
	}
	if other := orchestrator.taskWorkingIn(path, task.ID); other != "" {
		if err := orchestrator.dependencies.Repository.Delete(task.ID); err != nil {
			return "", err
		}
		orchestrator.dependencies.Publisher.Publish(domain.EventTaskRemoved, domain.TaskRemovedEvent{TaskID: task.ID})
		return other, nil
	}

	task.WorktreePath = path
	task.StartPoint = task.Branch
	task.UpdatedAt = time.Now()
	if err := orchestrator.dependencies.Repository.Save(task); err != nil {
		return "", err
	}
	orchestrator.publishTask(task)
	_ = orchestrator.dependencies.Worktrees.ExcludeFromGit(context.Background(), project.Path, orchestrator.dependencies.Contexts.ContextDirectory()+"/")
	taskContext := domain.TaskContext{TaskID: task.ID, IssueDescription: orchestrator.issueBrief(task)}
	if err := orchestrator.dependencies.Contexts.SaveTaskContext(taskContext); err != nil {
		return "", err
	}
	if err := orchestrator.dependencies.Layouts.Save(shellLayout(task.ID)); err != nil {
		return "", err
	}
	orchestrator.SetStatus(task.ID, domain.TaskStatusIdle)
	orchestrator.reportProgress(task.ID, domain.WorktreeCreationStepReady, "Ready")
	return task.ID, nil
}

// RemoveBlockingWorktree removes the worktree holding the branch of a task,
// then creates the worktree of the task again. Without force, uncommitted
// changes keep it. A worktree another task works in stays.
func (orchestrator *Orchestrator) RemoveBlockingWorktree(taskID string, force bool) error {
	task, project, path, err := orchestrator.blockingPath(taskID)
	if err != nil {
		return err
	}
	if path != "" {
		if orchestrator.taskWorkingIn(path, task.ID) != "" {
			return failures.New(failures.KindConflict, "another task works in this worktree: delete that task instead")
		}
		removal := orchestrator.removalOf(task, project)
		removal.WorktreePath, removal.Force = path, force
		if err := orchestrator.dependencies.Worktrees.Remove(context.Background(), removal); err != nil {
			return err
		}
	}
	orchestrator.SetStatus(task.ID, domain.TaskStatusCreating)
	request := CreateRequest{StartPoint: StartPoint{Kind: "existingBranch", Value: task.Branch}, WithoutAgent: true}
	orchestrator.prepareInBackground(task, project, request, domain.TaskContext{TaskID: task.ID})
	return nil
}

// blockingPath finds a task without a worktree, its project, and the
// worktree holding its branch, empty when none does.
func (orchestrator *Orchestrator) blockingPath(taskID string) (domain.Task, domain.Project, string, error) {
	task, err := orchestrator.dependencies.Repository.Find(taskID)
	if err != nil {
		return task, domain.Project{}, "", err
	}
	if task.IsMain() || task.WorktreePath != "" || task.Branch == "" {
		return task, domain.Project{}, "", nil
	}
	project, err := orchestrator.dependencies.Projects.Find(task.ProjectID)
	if err != nil {
		return task, project, "", err
	}
	path, err := orchestrator.dependencies.Worktrees.CheckedOutAt(context.Background(), project.Path, task.Branch)
	return task, project, path, err
}

// taskWorkingIn returns another task working in a worktree, empty when none does.
func (orchestrator *Orchestrator) taskWorkingIn(path string, besidesTaskID string) string {
	tasks, err := orchestrator.dependencies.Repository.List()
	if err != nil {
		return ""
	}
	for _, task := range tasks {
		if task.ID != besidesTaskID && task.WorktreePath != "" &&
			strings.EqualFold(filepath.Clean(task.WorktreePath), filepath.Clean(path)) {
			return task.ID
		}
	}
	return ""
}
