package workflows

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
)

// blueprintRepositoriesSettingKey keeps the addresses of the repositories.
const blueprintRepositoriesSettingKey = "workflows.blueprintRepositories"

// BlueprintRepository is a git repository whose workflows a team shares.
type BlueprintRepository struct {
	URL       string     `json:"url"`
	Workflows []Workflow `json:"workflows"`
	// Problems tells which files could not be read, and why.
	Problems []string `json:"problems"`
}

// BlueprintService shares workflows, as files or through git repositories. It
// only reads them: the user saves those to keep.
type BlueprintService struct {
	repository *Repository
	settings   Settings
	// directory holds the copies of the repositories.
	directory string
	// changing orders the changes of the list and of the copies.
	changing sync.Mutex
}

// NewBlueprintService returns the service, which copies repositories under
// the directory.
func NewBlueprintService(repository *Repository, settings Settings, directory string) *BlueprintService {
	return &BlueprintService{repository: repository, settings: settings, directory: directory}
}

// Export writes a workflow to a file.
func (service *BlueprintService) Export(workflowID string, path string) error {
	workflow, err := service.repository.Find(workflowID)
	if err != nil {
		return err
	}
	content, err := encodeBlueprint(workflow)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, content, blueprintFilePermissions); err != nil {
		return fmt.Errorf("writing the blueprint: %w", err)
	}
	return nil
}

// Read returns the workflow of a file, without saving it.
func (service *BlueprintService) Read(path string) (Workflow, error) {
	content, err := readBlueprintFile(path)
	if err != nil {
		return Workflow{}, err
	}
	return decodeBlueprint(content)
}

// Repositories returns the connected repositories, as they were last read.
func (service *BlueprintService) Repositories() ([]BlueprintRepository, error) {
	service.changing.Lock()
	defer service.changing.Unlock()
	urls, err := service.urls()
	if err != nil {
		return nil, err
	}
	repositories := make([]BlueprintRepository, len(urls))
	for index, url := range urls {
		repositories[index] = service.read(url)
	}
	return repositories, nil
}

// Connect copies a git repository and keeps its address. git uses the
// credentials and the SSH keys of the user.
func (service *BlueprintService) Connect(url string) (BlueprintRepository, error) {
	url = strings.TrimSpace(url)
	if url == "" || strings.HasPrefix(url, "-") {
		return BlueprintRepository{}, invalid("enter the address of the repository")
	}
	service.changing.Lock()
	defer service.changing.Unlock()
	urls, err := service.urls()
	if err != nil {
		return BlueprintRepository{}, err
	}
	if slices.Contains(urls, url) {
		return BlueprintRepository{}, invalid("this repository is already connected")
	}
	if err := service.fetch(url); err != nil {
		return BlueprintRepository{}, err
	}
	return service.read(url), service.saveURLs(append(urls, url))
}

// Refresh reads the latest workflows of a connected repository.
func (service *BlueprintService) Refresh(url string) (BlueprintRepository, error) {
	service.changing.Lock()
	defer service.changing.Unlock()
	urls, err := service.urls()
	if err != nil {
		return BlueprintRepository{}, err
	}
	if !slices.Contains(urls, url) {
		return BlueprintRepository{}, invalid("this repository is not connected")
	}
	if err := service.fetch(url); err != nil {
		return BlueprintRepository{}, err
	}
	return service.read(url), nil
}

// Disconnect forgets a repository and its copy. The workflows made from it
// stay.
func (service *BlueprintService) Disconnect(url string) error {
	service.changing.Lock()
	defer service.changing.Unlock()
	urls, err := service.urls()
	if err != nil {
		return err
	}
	if err := service.saveURLs(slices.DeleteFunc(urls, func(connected string) bool { return connected == url })); err != nil {
		return err
	}
	if err := os.RemoveAll(service.copyOf(url)); err != nil {
		return fmt.Errorf("deleting the copy of the repository: %w", err)
	}
	return nil
}

func (service *BlueprintService) urls() ([]string, error) {
	urls := []string{}
	value, found, err := service.settings.Get(blueprintRepositoriesSettingKey)
	if err != nil || !found {
		return urls, err
	}
	if err := json.Unmarshal([]byte(value), &urls); err != nil {
		return nil, fmt.Errorf("reading the blueprint repositories: %w", err)
	}
	return urls, nil
}

func (service *BlueprintService) saveURLs(urls []string) error {
	value, err := json.Marshal(urls)
	if err != nil {
		return fmt.Errorf("writing the blueprint repositories: %w", err)
	}
	return service.settings.Set(blueprintRepositoriesSettingKey, string(value))
}
