package app

import (
	"context"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/features/sandboxexits"
	"github.com/overdrive-app/overdrive/src/features/tasks"
)

// sandboxTasks gives the sandbox exits the task of an agent.
type sandboxTasks struct {
	repository *tasks.Repository
}

func (adapter sandboxTasks) Find(taskID string) (sandboxexits.Task, error) {
	task, err := adapter.repository.Find(taskID)
	if err != nil {
		return sandboxexits.Task{}, err
	}
	return sandboxexits.Task{ID: task.ID, Title: task.Title, ProjectID: task.ProjectID, WorktreePath: task.WorktreePath}, nil
}

// sandboxAgents shows that an agent waits for the user, which also notifies
// them.
type sandboxAgents struct {
	orchestrator *tasks.Orchestrator
}

func (adapter sandboxAgents) SetWaiting(taskID string, terminalID string, waiting bool) {
	if adapter.orchestrator.RunningSession(terminalID) == "" {
		// The agent stopped while it waited: its last status stays.
		return
	}
	status := domain.TaskStatusRunning
	if waiting {
		status = domain.TaskStatusWaitingForInput
	}
	adapter.orchestrator.SetAgentStatus(taskID, terminalID, status)
}

// commandLineSandbox gives the command line, and through it the MCP server,
// the way out of the sandbox.
type commandLineSandbox struct {
	broker *sandboxexits.Broker
}

func (adapter commandLineSandbox) Run(ctx context.Context, exit cli.SandboxExit) (cli.SandboxResult, error) {
	result, err := adapter.broker.Run(ctx, sandboxexits.Request(exit))
	return cli.SandboxResult(result), err
}
