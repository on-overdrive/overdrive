package sessions

import "github.com/overdrive-app/overdrive/src/domain"

// Service lets the frontend show the session history of a task.
type Service struct {
	repository *Repository
}

// NewService returns the sessions service.
func NewService(repository *Repository) *Service {
	return &Service{repository: repository}
}

// List returns the sessions of a task, newest first.
func (service *Service) List(taskID string) ([]domain.AgentSession, error) {
	return service.repository.List(taskID)
}
