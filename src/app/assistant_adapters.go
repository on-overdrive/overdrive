package app

import (
	"strings"

	"github.com/overdrive-app/overdrive/src/features/agents"
	"github.com/overdrive-app/overdrive/src/features/assistant"
	"github.com/overdrive-app/overdrive/src/features/projects"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// assistantAgents gives the assistant the command of an agent, with the
// model chosen in its options. Its mode is left out: the assistant never
// lets an agent act.
type assistantAgents struct {
	registry *agents.Registry
	options  *agents.Service
}

func (adapter assistantAgents) Command(providerIdentifier string) (assistant.Command, error) {
	provider, err := adapter.registry.Find(providerIdentifier)
	if err != nil {
		return assistant.Command{}, err
	}
	name := provider.Descriptor().DisplayName
	oneShot, supported := provider.(agents.OneShotProvider)
	if !supported {
		return assistant.Command{}, failures.New(failures.KindInvalidInput,
			name+" cannot answer the assistant: choose Claude Code, Codex or OpenCode as the default agent")
	}
	model := strings.TrimSpace(adapter.options.Options()[providerIdentifier].Model)
	return assistant.Command{AgentName: name, Arguments: oneShot.OneShot(model).Arguments}, nil
}

// assistantProjects tells the assistant where a project is.
type assistantProjects struct {
	repository *projects.Repository
}

func (adapter assistantProjects) Directory(projectID string) (string, error) {
	project, err := adapter.repository.Find(projectID)
	return project.Path, err
}
