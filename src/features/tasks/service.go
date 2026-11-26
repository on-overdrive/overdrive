package tasks

import "github.com/overdrive-app/overdrive/src/domain"

// Service is the part of the orchestrator the frontend calls.
type Service struct {
	orchestrator *Orchestrator
	repository   *Repository
}

// NewService returns the frontend facade of the orchestrator.
func NewService(orchestrator *Orchestrator, repository *Repository) *Service {
	return &Service{orchestrator: orchestrator, repository: repository}
}

// List returns every task, newest first.
func (service *Service) List() ([]domain.Task, error) {
	return service.repository.List()
}

// Create starts preparing a new task and returns it right away.
func (service *Service) Create(request CreateRequest) (domain.Task, error) {
	return service.orchestrator.Create(request)
}

// Start runs the agent of a task in a new session.
func (service *Service) Start(taskID string) error {
	return service.orchestrator.Start(taskID)
}

// StartWith runs an agent of the given provider in a workspace, such as a
// first agent in the main workspace of a project.
func (service *Service) StartWith(taskID string, providerIdentifier string) error {
	return service.orchestrator.StartWith(taskID, providerIdentifier)
}

// Resume continues the last agent session of a task.
func (service *Service) Resume(taskID string) error {
	return service.orchestrator.Resume(taskID)
}

// Stop ends the agent of a task.
func (service *Service) Stop(taskID string) error {
	return service.orchestrator.Stop(taskID)
}

// Rename changes the title of a task.
func (service *Service) Rename(taskID string, title string) (domain.Task, error) {
	return service.orchestrator.Rename(taskID, title)
}

// Delete removes a task and its worktree.
func (service *Service) Delete(request DeleteRequest) error {
	return service.orchestrator.Delete(request)
}

// MarkSeen clears the attention status of a task once the user looked at
// it: a completed turn becomes idle.
func (service *Service) MarkSeen(taskID string) error {
	task, err := service.repository.Find(taskID)
	if err != nil {
		return err
	}
	if task.Status == domain.TaskStatusCompleted {
		service.orchestrator.SetStatus(taskID, domain.TaskStatusIdle)
	}
	return nil
}
