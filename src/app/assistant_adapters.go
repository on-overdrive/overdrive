package app

import (
	"cmp"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/agents"
	"github.com/overdrive-app/overdrive/src/features/assistant"
	"github.com/overdrive-app/overdrive/src/features/projects"
	"github.com/overdrive-app/overdrive/src/features/terminals"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/terminaltext"
)

// assistantAgents gives the assistant the command of an agent, with the
// model chosen in its options. Its mode is left out: the assistant never
// lets an agent act.
type assistantAgents struct {
	registry *agents.Registry
	options  *agents.Service
	// work can have its own model and effort.
	work domain.AgentWork
}

func (adapter assistantAgents) Command(providerIdentifier string) (assistant.Command, error) {
	return adapter.commandWith(providerIdentifier, agents.WorkOptions{})
}

// commandWith is the command with a model or an effort chosen for this once.
func (adapter assistantAgents) commandWith(providerIdentifier string, once agents.WorkOptions) (assistant.Command, error) {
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
	options := adapter.options.Options()[providerIdentifier]
	chosen := options.Work[adapter.work]
	model := cmp.Or(strings.TrimSpace(once.Model), strings.TrimSpace(chosen.Model), strings.TrimSpace(options.Model))
	effort := adapter.options.Catalogs()[providerIdentifier].EffortArgumentsFor(cmp.Or(once.Effort, chosen.Effort))
	answering := oneShot.OneShot(model, effort...)
	return assistant.Command{AgentName: name, Arguments: answering.Arguments, Environment: answering.Environment}, nil
}

// assistantProjects tells the assistant where a project is.
type assistantProjects struct {
	repository *projects.Repository
}

func (adapter assistantProjects) Directory(projectID string) (string, error) {
	project, err := adapter.repository.Find(projectID)
	return project.Path, err
}

// assistantTerminals gives the assistant what a terminal printed.
type assistantTerminals struct {
	manager *terminals.Manager
}

func (adapter assistantTerminals) Output(terminalID string) (assistant.TerminalOutput, error) {
	description, err := adapter.manager.Describe(terminalID)
	if err != nil {
		return assistant.TerminalOutput{}, err
	}
	snapshot, err := adapter.manager.Snapshot(terminalID)
	if err != nil {
		return assistant.TerminalOutput{}, err
	}
	data, err := base64.StdEncoding.DecodeString(snapshot.Data)
	if err != nil {
		return assistant.TerminalOutput{}, fmt.Errorf("decoding the output of terminal %s: %w", terminalID, err)
	}
	return assistant.TerminalOutput{
		Text:     terminaltext.Plain(data),
		Running:  description.Running,
		ExitCode: description.ExitCode,
	}, nil
}
