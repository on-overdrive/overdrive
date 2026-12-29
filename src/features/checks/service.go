// Package checks runs the command that tells whether the work done in a
// worktree is good, such as the tests of its project.
package checks

import (
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// commandKeyPrefix is the setting key of the command of a project.
const commandKeyPrefix = "projects.checks.command."

// Settings keeps the commands; the settings feature implements it.
type Settings interface {
	Get(key string) (string, bool, error)
	Set(key string, value string) error
}

// Service lets the user set the checks of a project. No agent can: it would
// weaken what its own work is held to.
type Service struct {
	settings Settings
}

// NewService returns the service of the checks.
func NewService(settings Settings) *Service {
	return &Service{settings: settings}
}

// Command returns the command that checks a project; empty without one.
func (service *Service) Command(projectID string) (string, error) {
	command, _, err := service.settings.Get(commandKeyPrefix + projectID)
	return command, err
}

// Save sets the command that checks a project; an empty one removes it.
func (service *Service) Save(projectID string, command string) error {
	if projectID == "" {
		return failures.New(failures.KindInvalidInput, "choose a project")
	}
	return service.settings.Set(commandKeyPrefix+projectID, strings.TrimSpace(command))
}
