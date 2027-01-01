package tasks

import (
	"context"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

// branchWatchInterval is how often the checked out branches are read. Reading
// a HEAD file is cheap, and a user switching branches in a terminal sees the
// sidebar follow within moments.
const branchWatchInterval = 2 * time.Second

// WatchBranches keeps the branch of every workspace in step with what its
// folder has checked out, until the context ends.
func (orchestrator *Orchestrator) WatchBranches(ctx context.Context) {
	ticker := time.NewTicker(branchWatchInterval)
	defer ticker.Stop()
	for {
		orchestrator.RefreshBranches()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// RefreshBranches records the branch each workspace has checked out, when it
// changed: the user switched in a terminal, or an agent checked out another
// branch. The main workspace is named after its branch.
func (orchestrator *Orchestrator) RefreshBranches() {
	tasks, err := orchestrator.dependencies.Repository.List()
	if err != nil {
		return
	}
	for _, task := range tasks {
		if task.WorktreePath == "" || task.Status == domain.TaskStatusCreating {
			continue
		}
		branch, err := orchestrator.dependencies.Branches.CurrentBranch(task.WorktreePath)
		if err != nil || branch == task.Branch {
			continue
		}
		orchestrator.updateBranch(task.ID, branch)
	}
}

func (orchestrator *Orchestrator) updateBranch(taskID string, branch string) {
	unlock := orchestrator.lockTask(taskID)
	defer unlock()
	task, err := orchestrator.dependencies.Repository.Find(taskID)
	if err != nil || task.Branch == branch {
		return
	}
	task.Branch = branch
	if task.Kind == domain.TaskKindMain {
		task.Title = branch
	}
	task.UpdatedAt = time.Now()
	if orchestrator.dependencies.Repository.Save(task) != nil {
		return
	}
	orchestrator.publishTask(task)
	// A plain folder with a branch became a git repository.
	if project, err := orchestrator.dependencies.Projects.Find(task.ProjectID); err == nil && !project.GitRepository {
		orchestrator.dependencies.Publisher.Publish(domain.EventProjectChanged, domain.ProjectEvent{ProjectID: project.ID})
	}
}
