package conversations

import (
	"context"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

// remoteControlInterval is how often the running agents are looked at for
// their remote control.
const remoteControlInterval = 2 * time.Second

// RemoteControls returns the running agents whose remote control is on.
func (service *Service) RemoteControls() []domain.RemoteControlChangedEvent {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	events := []domain.RemoteControlChangedEvent{}
	for _, event := range service.remoteControls {
		events = append(events, event)
	}
	return events
}

// WatchRemoteControl follows the remote control of the running agents until
// the context ends, and publishes that of an agent when it changes.
func WatchRemoteControl(ctx context.Context, service *Service, agents RunningAgentSource, remoteSessions RemoteSessionLocator) {
	ticker := time.NewTicker(remoteControlInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			service.refreshRemoteControls(agents, remoteSessions)
		}
	}
}

func (service *Service) refreshRemoteControls(agents RunningAgentSource, remoteSessions RemoteSessionLocator) {
	current := map[string]domain.RemoteControlChangedEvent{}
	for terminalID, taskID := range agents.RunningAgents() {
		session, found, err := service.sessions.LatestSession(taskID, terminalID)
		if err != nil || !found {
			continue
		}
		if url := remoteSessions.RemoteSessionURL(session.ProviderIdentifier, session.ProviderSessionIdentifier); url != "" {
			current[terminalID] = domain.RemoteControlChangedEvent{TaskID: taskID, TerminalID: terminalID, URL: url}
		}
	}
	service.mutex.Lock()
	previous := service.remoteControls
	service.remoteControls = current
	service.mutex.Unlock()
	if service.publisher == nil {
		return
	}
	for terminalID, event := range current {
		if previous[terminalID] != event {
			service.publisher.Publish(domain.EventRemoteControlChanged, event)
		}
	}
	for terminalID, event := range previous {
		if _, still := current[terminalID]; !still {
			event.URL = ""
			service.publisher.Publish(domain.EventRemoteControlChanged, event)
		}
	}
}
