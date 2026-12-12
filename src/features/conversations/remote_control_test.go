package conversations

import (
	"slices"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

type fakeRunningAgents map[string]string

func (agents fakeRunningAgents) RunningAgents() map[string]string { return agents }

type fakeRemoteSessions map[string]string

func (sessions fakeRemoteSessions) RemoteSessionURL(_ string, sessionIdentifier string) string {
	return sessions[sessionIdentifier]
}

func TestRemoteControlIsPublishedWhenItChanges(t *testing.T) {
	const page = "https://claude.ai/code/session_abc"
	terminalID := domain.AgentTerminalID("task")
	bus := eventbus.New()
	var published []string
	bus.SubscribeAll(func(event eventbus.Event) {
		published = append(published, event.Payload.(domain.RemoteControlChangedEvent).URL)
	})
	sessions := fakeSessions{terminalID: {ID: "1", ProviderIdentifier: "claude-code", ProviderSessionIdentifier: "s1"}}
	service := NewService(sessions, fakeTranscripts{}, &recordingTerminal{}, fakeWorktrees{}, bus)
	running := fakeRunningAgents{terminalID: "task"}
	on := fakeRemoteSessions{"s1": page}

	steps := []struct {
		name   string
		agents fakeRunningAgents
		remote fakeRemoteSessions
		want   []string
		active int
	}{
		{"off", running, nil, nil, 0},
		{"switched on", running, on, []string{page}, 1},
		{"unchanged", running, on, nil, 1},
		{"switched off", running, nil, []string{""}, 0},
		{"on again", running, on, []string{page}, 1},
		{"agent stopped", nil, on, []string{""}, 0},
	}
	for _, step := range steps {
		published = nil
		service.refreshRemoteControls(step.agents, step.remote)
		if !slices.Equal(published, step.want) || len(service.RemoteControls()) != step.active {
			t.Fatalf("%s: published %q, %d active", step.name, published, len(service.RemoteControls()))
		}
	}
}
