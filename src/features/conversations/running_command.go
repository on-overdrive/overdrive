package conversations

import (
	"slices"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// UseRunningCommands sets what tells the commands a session runs. It is a
// package function so it does not cross the Wails bridge.
func UseRunningCommands(service *Service, commands RunningCommandSource) {
	service.mutex.Lock()
	service.runningCommands = commands
	service.mutex.Unlock()
}

// RunningCommand returns the command the agent of a terminal runs in the
// foreground, empty for none. While the agent is not at work, the user ran it
// in its shell mode; the transcript holds it only once it ends.
func (service *Service) RunningCommand(taskID string, terminalID string) (string, error) {
	if !domain.IsAgentTerminal(taskID, terminalID) {
		return "", failures.New(failures.KindInvalidInput, "this terminal runs no agent")
	}
	service.mutex.Lock()
	source := service.runningCommands
	tracking := service.shells[terminalID]
	service.mutex.Unlock()
	if source == nil {
		return "", nil
	}
	session, found, err := service.sessions.LatestSession(taskID, terminalID)
	if err != nil || !found {
		return "", err
	}
	background := []string{}
	if tracking != nil {
		tracking.mutex.Lock()
		for _, shell := range tracking.shells {
			background = append(background, shell.script)
		}
		tracking.mutex.Unlock()
	}
	for _, command := range source.RunningShellCommands(session.ProviderIdentifier, session.ProviderSessionIdentifier) {
		if !slices.Contains(background, command) {
			return command, nil
		}
	}
	return "", nil
}
