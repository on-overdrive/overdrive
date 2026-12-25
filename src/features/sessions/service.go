package sessions

import "github.com/overdrive-app/overdrive/src/domain"

// Service lets the frontend show the session history of a task.
type Service struct {
	repository  *Repository
	transcripts Transcripts
}

// NewService returns the sessions service.
func NewService(repository *Repository, transcripts Transcripts) *Service {
	return &Service{repository: repository, transcripts: transcripts}
}

// List returns every run of the agents of a task, newest first.
func (service *Service) List(taskID string) ([]domain.AgentSession, error) {
	return service.repository.List(taskID)
}
