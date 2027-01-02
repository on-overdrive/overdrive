package diffs

import (
	"context"
	"os"
	"path/filepath"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

// submodulesFile lists the submodules of a worktree.
const submodulesFile = ".gitmodules"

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

// DiffersFromBase reports whether the worktree changed since it left the base.
func (service *Service) DiffersFromBase(worktreePath string, baseRevision string) (bool, error) {
	return DiffersFromBase(context.Background(), worktreePath, baseRevision)
}

// OfCommit returns the changes a commit made to one file, to review it from
// the history.
func (service *Service) OfCommit(worktreePath string, hash string, path string, previousPath string) ([]domain.FileChange, error) {
	return OfCommit(context.Background(), worktreePath, hash, path, previousPath)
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

// ImageVersions returns a changed image before and after its staged or
// unstaged change, to show them side by side.
func (service *Service) ImageVersions(worktreePath string, path string, previousPath string, staged bool) (ImageVersions, error) {
	return ReadImageVersions(context.Background(), worktreePath, path, previousPath, staged)
}

// TextVersionsAgainstBase returns a changed file where the worktree left the
// base and in the worktree, to review it side by side.
func (service *Service) TextVersionsAgainstBase(worktreePath string, baseRevision string, path string, previousPath string) (TextVersions, error) {
	return ReadTextVersionsAgainstBase(context.Background(), worktreePath, baseRevision, path, previousPath)
}

// ImageVersionsAgainstBase returns a changed image where the worktree left the
// base and in the worktree, to review them side by side.
func (service *Service) ImageVersionsAgainstBase(worktreePath string, baseRevision string, path string, previousPath string) (ImageVersions, error) {
	return ReadImageVersionsAgainstBase(context.Background(), worktreePath, baseRevision, path, previousPath)
}

// HidesSubmoduleEdits reports whether the changes of a worktree leave out the
// edits inside its submodules: once an agent ran in a sandbox there, git does
// not look into them, as it would run the programs they set up.
func (service *Service) HidesSubmoduleEdits(worktreePath string) bool {
	if !gitcommand.Protected(worktreePath) {
		return false
	}
	_, err := os.Stat(filepath.Join(worktreePath, submodulesFile))
	return err == nil
}
