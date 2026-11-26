// Package contexts manages what each agent knows when it starts: reusable
// context profiles and the context of each task, rendered into the worktree.
package contexts

import "github.com/overdrive-app/overdrive/src/domain"

// Service lets the frontend edit profiles and task contexts.
type Service struct {
	profiles     *ProfileRepository
	taskContexts *TaskContextRepository
}

// NewService returns the contexts service.
func NewService(profiles *ProfileRepository, taskContexts *TaskContextRepository) *Service {
	return &Service{profiles: profiles, taskContexts: taskContexts}
}

// Profiles returns every context profile.
func (service *Service) Profiles() ([]domain.ContextProfile, error) {
	return service.profiles.List()
}

// SaveProfile creates or updates a user profile.
func (service *Service) SaveProfile(profile domain.ContextProfile) (domain.ContextProfile, error) {
	return service.profiles.Save(profile)
}

// DeleteProfile removes a user profile.
func (service *Service) DeleteProfile(identifier string) error {
	return service.profiles.Delete(identifier)
}

// TaskContext returns the context of a task.
func (service *Service) TaskContext(taskID string) (domain.TaskContext, error) {
	return service.taskContexts.Find(taskID)
}

// SaveTaskContext stores the context of a task. The agent reads it the next
// time it starts or resumes.
func (service *Service) SaveTaskContext(taskContext domain.TaskContext) error {
	return service.taskContexts.Save(taskContext)
}
