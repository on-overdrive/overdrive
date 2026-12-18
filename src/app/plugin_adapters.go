package app

import (
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/plugins"
	"github.com/overdrive-app/overdrive/src/features/tasks"
)

// pluginTaskTitleLength bounds the title taken from the prompt of a task a
// plugin creates without one.
const pluginTaskTitleLength = 60

// pluginTasks lists and creates tasks for plugins.
type pluginTasks struct {
	orchestrator *tasks.Orchestrator
	service      *tasks.Service
}

func (adapter pluginTasks) List() ([]domain.Task, error) {
	return adapter.service.List()
}

func (adapter pluginTasks) Create(request plugins.TaskCreation) (domain.Task, error) {
	title := strings.TrimSpace(request.Title)
	if title == "" {
		title, _, _ = strings.Cut(strings.TrimSpace(request.Prompt), "\n")
		if runes := []rune(title); len(runes) > pluginTaskTitleLength {
			title = string(runes[:pluginTaskTitleLength])
		}
	}
	return adapter.orchestrator.Create(tasks.CreateRequest{
		ProjectID:          request.ProjectID,
		Title:              title,
		ProviderIdentifier: request.ProviderIdentifier,
		StartPoint:         tasks.StartPoint{Kind: "base"},
		Prompt:             request.Prompt,
	})
}

func (adapter pluginTasks) StartAgent(request plugins.AgentStart) error {
	return adapter.orchestrator.StartPromptedAgent(tasks.AgentStartRequest{
		TaskID:             request.TaskID,
		TerminalID:         request.TerminalID,
		ProviderIdentifier: request.ProviderIdentifier,
		Prompt:             request.Prompt,
	})
}
