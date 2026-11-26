package diffs

import (
	"context"

	"github.com/overdrive-app/overdrive/src/domain"
)

// Service lets the frontend read the changes of a worktree and follow them.
type Service struct {
	watcher *ChangeWatcher
}

// NewService returns the diffs service.
func NewService(watcher *ChangeWatcher) *Service {
	return &Service{watcher: watcher}
}

// AgainstBase returns every change since the worktree left the base.
func (service *Service) AgainstBase(worktreePath string, baseRevision string) ([]domain.FileChange, error) {
	return AgainstBase(context.Background(), worktreePath, baseRevision)
}

// Unstaged returns the changes not yet staged, untracked files included.
func (service *Service) Unstaged(worktreePath string) ([]domain.FileChange, error) {
	return Unstaged(context.Background(), worktreePath)
}

// Staged returns the staged changes.
func (service *Service) Staged(worktreePath string) ([]domain.FileChange, error) {
	return Staged(context.Background(), worktreePath)
}

// Watch announces changes of the worktree of a task until Unwatch.
func (service *Service) Watch(taskID string, worktreePath string) {
	service.watcher.Watch(taskID, worktreePath)
}

// Unwatch stops announcing changes of the worktree of a task.
func (service *Service) Unwatch(taskID string) {
	service.watcher.Unwatch(taskID)
}
