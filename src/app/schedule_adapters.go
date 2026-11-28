package app

import (
	"github.com/overdrive-app/overdrive/src/features/agents"
	"github.com/overdrive-app/overdrive/src/features/schedules"
	"github.com/overdrive-app/overdrive/src/features/tasks"
)

// scheduledTaskStarter creates the worktree task of a due schedule.
type scheduledTaskStarter struct {
	orchestrator *tasks.Orchestrator
}

func (starter scheduledTaskStarter) StartTask(request schedules.TaskRequest) (string, error) {
	task, err := starter.orchestrator.Create(tasks.CreateRequest{
		ProjectID:                request.ProjectID,
		Title:                    request.Title,
		ProviderIdentifier:       request.ProviderIdentifier,
		ContextProfileIdentifier: request.ContextProfileIdentifier,
		StartPoint:               tasks.StartPoint{Kind: "base"},
		Prompt:                   request.Prompt,
	})
	return task.ID, err
}

// scheduledAgents tells which agents can work from a prompt.
type scheduledAgents struct {
	registry *agents.Registry
}

func (catalog scheduledAgents) SupportsPrompt(providerIdentifier string) bool {
	provider, err := catalog.registry.Find(providerIdentifier)
	return err == nil && provider.Descriptor().SupportsPrompt
}
