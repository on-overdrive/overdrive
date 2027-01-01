// Package projects registers the folders Overdrive works on, git
// repositories or plain folders, and clones repositories.
package projects

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

// cloneTimeout bounds a clone, which downloads the whole history.
const cloneTimeout = 15 * time.Minute

// Service lets the frontend add, clone, list and remove projects.
type Service struct {
	repository *Repository
	publisher  eventbus.Publisher
}

// NewService returns the projects service. It announces added and removed
// projects so the tasks feature keeps their main workspace.
func NewService(repository *Repository, publisher eventbus.Publisher) *Service {
	return &Service{repository: repository, publisher: publisher}
}

// List returns every project. A plain folder that has become the root of a
// git repository since it was added, by git init or a clone, is recorded as
// a repository from then on.
func (service *Service) List() ([]domain.Project, error) {
	projects, err := service.repository.List()
	if err != nil {
		return nil, err
	}
	for index := range projects {
		if projects[index].GitRepository {
			continue
		}
		if detected, changed := detectRepository(projects[index]); changed {
			if err := service.repository.Save(detected); err != nil {
				return nil, err
			}
			projects[index] = detected
		}
	}
	return projects, nil
}

// detectRepository tells whether the folder of a plain project is now the
// root of a git repository. It asks git only when the folder holds a .git
// entry, so listing plain folders stays cheap.
func detectRepository(project domain.Project) (domain.Project, bool) {
	if _, err := os.Stat(filepath.Join(project.Path, ".git")); err != nil {
		return project, false
	}
	ctx := context.Background()
	root, err := repositoryRoot(ctx, project.Path)
	if err != nil || resolveLinks(root) != resolveLinks(project.Path) {
		return project, false
	}
	project.GitRepository = true
	if project.BaseBranch == "" {
		project.BaseBranch = detectBaseBranch(ctx, project.Path)
	}
	return project, true
}

// Add registers a folder. Inside a git repository, the repository root is
// registered; any other folder is registered as is, without worktrees.
// Adding the same folder twice returns the existing project.
func (service *Service) Add(path string) (domain.Project, error) {
	if strings.TrimSpace(path) == "" {
		return domain.Project{}, failures.New(failures.KindInvalidInput, "choose a folder")
	}
	folder, err := filepath.Abs(path)
	if err != nil {
		return domain.Project{}, failures.Wrap(failures.KindInvalidInput, "invalid folder "+path, err)
	}
	if information, err := os.Stat(folder); err != nil || !information.IsDir() {
		return domain.Project{}, failures.New(failures.KindNotFound, folder+" is not a folder")
	}

	ctx := context.Background()
	project := domain.Project{ID: domain.NewIdentifier(), CreatedAt: time.Now()}
	if root, err := repositoryRoot(ctx, folder); err == nil {
		project.Path = root
		project.GitRepository = true
		project.BaseBranch = detectBaseBranch(ctx, root)
	} else {
		project.Path = resolveLinks(folder)
	}
	project.Name = filepath.Base(project.Path)

	if existing, found, err := service.repository.FindByPath(project.Path); err != nil || found {
		return existing, err
	}
	if err := project.Validate(); err != nil {
		return domain.Project{}, err
	}
	if project.Position, err = service.repository.NextPosition(); err != nil {
		return domain.Project{}, err
	}
	if err := service.repository.Save(project); err != nil {
		return domain.Project{}, err
	}
	service.publisher.Publish(domain.EventProjectAdded, domain.ProjectEvent{ProjectID: project.ID})
	return project, nil
}

// Clone clones a repository into a new folder of the parent folder, named
// after the repository, and registers it.
func (service *Service) Clone(url string, parentFolder string) (domain.Project, error) {
	url = strings.TrimSpace(url)
	if url == "" {
		return domain.Project{}, failures.New(failures.KindInvalidInput, "enter the address of the repository")
	}
	name := RepositoryNameOf(url)
	if name == "" {
		return domain.Project{}, failures.New(failures.KindInvalidInput, "cannot name a folder after "+url)
	}
	destination := filepath.Join(parentFolder, name)
	if _, err := os.Stat(destination); err == nil {
		return domain.Project{}, failures.New(failures.KindConflict, destination+" already exists")
	}

	ctx, cancel := context.WithTimeout(context.Background(), cloneTimeout)
	defer cancel()
	if _, err := gitcommand.NewRunner(parentFolder).Run(ctx, "clone", "--", url, destination); err != nil {
		return domain.Project{}, failures.Wrap(failures.KindGitFailed, "the clone failed", err)
	}
	return service.Add(destination)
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

// SetPinned keeps a project at the top of the sidebar, or releases it.
func (service *Service) SetPinned(projectID string, pinned bool) (domain.Project, error) {
	return service.update(projectID, func(project *domain.Project) { project.Pinned = pinned })
}

// SetHidden folds a project away in the sidebar, or shows it again.
func (service *Service) SetHidden(projectID string, hidden bool) (domain.Project, error) {
	return service.update(projectID, func(project *domain.Project) { project.Hidden = hidden })
}

// SetAvatar customises the square shown before the project name; empty
// values restore the color and letter derived from the name.
func (service *Service) SetAvatar(projectID string, color string, letter string) (domain.Project, error) {
	letter = strings.TrimSpace(letter)
	if err := domain.ValidateAvatar(color, letter); err != nil {
		return domain.Project{}, err
	}
	return service.update(projectID, func(project *domain.Project) {
		project.AvatarColor = strings.ToLower(color)
		project.AvatarLetter = letter
	})
}

// SetClaudeAccount chooses the Claude account the new agents of the project
// use; empty for the default one. A session keeps the account it began with.
func (service *Service) SetClaudeAccount(projectID string, account string) (domain.Project, error) {
	return service.update(projectID, func(project *domain.Project) { project.ClaudeAccount = strings.TrimSpace(account) })
}

// Reorder places the projects and groups in the given order.
func (service *Service) Reorder(identifiers []string) error {
	return service.repository.Reorder(identifiers)
}

func (service *Service) update(projectID string, change func(project *domain.Project)) (domain.Project, error) {
	project, err := service.repository.Find(projectID)
	if err != nil {
		return domain.Project{}, err
	}
	change(&project)
	return project, service.repository.Save(project)
}

// Remove forgets a project and its tasks. Its folder and worktrees stay on
// disk.
func (service *Service) Remove(projectID string) error {
	service.publisher.Publish(domain.EventProjectRemoving, domain.ProjectEvent{ProjectID: projectID})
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

// RepositoryNameOf derives the folder name of a clone from its address:
// "git@github.com:owner/tool.git" and "https://host/owner/tool" give "tool".
func RepositoryNameOf(url string) string {
	trimmed := strings.TrimRight(strings.TrimSpace(url), "/")
	trimmed = strings.TrimSuffix(trimmed, ".git")
	if index := strings.LastIndexAny(trimmed, "/:"); index >= 0 {
		trimmed = trimmed[index+1:]
	}
	return trimmed
}

func resolveLinks(folder string) string {
	if resolved, err := filepath.EvalSymlinks(folder); err == nil {
		return resolved
	}
	return folder
}
