// Package projects registers the git repositories overdrive works on.
package projects

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Service lets the frontend add, list and remove projects.
type Service struct {
	repository *Repository
}

// NewService returns the projects service.
func NewService(repository *Repository) *Service {
	return &Service{repository: repository}
}

// List returns every project.
func (service *Service) List() ([]domain.Project, error) {
	return service.repository.List()
}

// Add registers the repository holding the path. Adding the same repository
// twice returns the existing project.
func (service *Service) Add(path string) (domain.Project, error) {
	if strings.TrimSpace(path) == "" {
		return domain.Project{}, failures.New(failures.KindInvalidInput, "choose a folder")
	}
	ctx := context.Background()

	root, err := repositoryRoot(ctx, path)
	if err != nil {
		return domain.Project{}, err
	}
	if existing, found, err := service.repository.FindByPath(root); err != nil || found {
		return existing, err
	}

	project := domain.Project{
		ID:         domain.NewIdentifier(),
		Name:       filepath.Base(root),
		Path:       root,
		BaseBranch: detectBaseBranch(ctx, root),
		CreatedAt:  time.Now(),
	}
	if err := project.Validate(); err != nil {
		return domain.Project{}, err
	}
	return project, service.repository.Save(project)
}

// SetBaseBranch changes the branch new tasks of the project start from.
func (service *Service) SetBaseBranch(projectID string, branch string) (domain.Project, error) {
	project, err := service.repository.Find(projectID)
	if err != nil {
		return domain.Project{}, err
	}
	project.BaseBranch = strings.TrimSpace(branch)
	if err := project.Validate(); err != nil {
		return domain.Project{}, err
	}
	return project, service.repository.Save(project)
}

// Remove forgets a project. Its worktrees stay on disk.
func (service *Service) Remove(projectID string) error {
	return service.repository.Delete(projectID)
}

// Configuration returns the overdrive.yaml settings of a project.
func (service *Service) Configuration(projectID string) (domain.ProjectConfiguration, error) {
	project, err := service.repository.Find(projectID)
	if err != nil {
		return domain.ProjectConfiguration{}, err
	}
	return LoadConfiguration(project.Path)
}
