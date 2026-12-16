package app

import (
	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/agents"
	"github.com/overdrive-app/overdrive/src/features/bots"
	"github.com/overdrive-app/overdrive/src/features/schedules"
	"github.com/overdrive-app/overdrive/src/features/tasks"
)

// scheduledTaskStarter creates the worktree task of a due schedule; the
// schedule of a bot wakes it instead.
type scheduledTaskStarter struct {
	orchestrator *tasks.Orchestrator
	bots         *bots.Service
}

func (starter scheduledTaskStarter) StartTask(request schedules.TaskRequest) (string, error) {
	if bot, found := bots.OfProject(starter.bots, request.ProjectID); found {
		_, err := bots.StartInBackground(starter.bots, bot.ID, bots.ScheduleJob(request.ScheduleID), request.Prompt, request.Title)
		activity := bots.Activity{Kind: bots.ActivitySchedule, Action: "woken by a schedule", Detail: request.Title}
		if err != nil {
			activity.Failed, activity.Error = true, err.Error()
		}
		_ = bots.Record(starter.bots, bot.ID, activity)
		bot, _ = bots.FindByName(starter.bots, bot.Name)
		return bot.TaskID, err
	}
	task, err := starter.orchestrator.Create(tasks.CreateRequest{
		ProjectID:                request.ProjectID,
		Title:                    request.Title,
		ProviderIdentifier:       request.ProviderIdentifier,
		ContextProfileIdentifier: request.ContextProfileIdentifier,
		StartPoint:               tasks.StartPoint{Kind: "base"},
		Prompt:                   request.Prompt,
		Work:                     domain.AgentWorkSchedule,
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
