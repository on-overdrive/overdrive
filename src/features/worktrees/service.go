package worktrees

import "context"

// Service lets the frontend inspect the worktrees and branches of a
// repository. Creating and removing worktrees goes through tasks.
type Service struct {
	manager *Manager
}

// NewService returns the frontend facade of the manager.
func NewService(manager *Manager) *Service {
	return &Service{manager: manager}
}

// List returns the worktrees of a repository.
func (service *Service) List(repositoryPath string) ([]ListedWorktree, error) {
	return service.manager.List(context.Background(), repositoryPath)
}

// Size returns how many bytes the files of a worktree or project folder hold.
func (service *Service) Size(ctx context.Context, path string) (int64, error) {
	return folderSize(ctx, path)
}

// Branches returns the branches a new task can start from.
func (service *Service) Branches(repositoryPath string) ([]Branch, error) {
	return service.manager.Branches(context.Background(), repositoryPath)
}
