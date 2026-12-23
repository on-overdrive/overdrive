package app

import (
	"log/slog"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/conversations"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/features/teams"
	"github.com/overdrive-app/overdrive/src/features/workflows"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// workflowAgents gives the messages the user writes in the factory to the
// agents, unsigned: they are the words of the user.
type workflowAgents struct {
	agents teamAgents
	tasks  *tasks.Service
}

func (adapter workflowAgents) Runs(taskID string) (bool, error) {
	agent, found, err := adapter.agents.agentOf(teams.Recipient{TaskID: taskID})
	return found && agent.Running, err
}

// Tell follows the rule of conversations.TellForUser: from the factory, the user
// does not see a permission the message could grant.
func (adapter workflowAgents) Tell(instruction workflows.Instruction) error {
	agent, found, err := adapter.agents.agentOf(teams.Recipient{TaskID: instruction.TaskID})
	if err != nil {
		return err
	}
	if !found {
		return failures.New(failures.KindConflict, "this task has no agent: open it to start one")
	}
	if agent.Running {
		return conversations.TellForUser(adapter.agents.agents.conversations, adapter.agents.agents.guided(agent), instruction.Message)
	}
	if !adapter.agents.agents.launcher.SupportsPrompt(agent.Agent) {
		return failures.New(failures.KindConflict, "this agent cannot start with a message: open the task to start it")
	}
	return adapter.tasks.StartAgent(tasks.AgentStartRequest{
		TaskID:     instruction.TaskID,
		TerminalID: domain.AgentTerminalID(instruction.TaskID),
		Prompt:     instruction.Message,
		Resume:     true,
		StartFresh: instruction.StartFresh,
	})
}

// TellAutomatically holds the message back while the work gate is shut, and
// never starts an agent the user stopped again.
func (adapter workflowAgents) TellAutomatically(instruction workflows.Instruction) error {
	agent, found, err := adapter.agents.agentOf(teams.Recipient{TaskID: instruction.TaskID})
	if err != nil {
		return err
	}
	if reason, paused := adapter.agents.gate.Paused(agent.Agent); found && paused {
		return failures.New(failures.KindConflict, reason)
	}
	if !found || !agent.Running {
		return failures.New(failures.KindConflict, "the agent does not run: write to it to start it again")
	}
	return adapter.Tell(instruction)
}

// workflowStandings tells the agents the stage of their task.
type workflowStandings struct {
	repository *workflows.Repository
}

func (adapter workflowStandings) Standing(taskID string) (*domain.WorkflowStanding, error) {
	return workflows.StandingOf(adapter.repository, taskID)
}

// commandLineStages lets the agents move the tasks through their workflow.
type commandLineStages struct {
	service *workflows.Service
}

func (adapter commandLineStages) Standing(taskID string) (domain.WorkflowStanding, error) {
	return workflows.Standing(adapter.service, taskID)
}

func (adapter commandLineStages) Finish(taskID string, finished string, next string) (domain.WorkflowStanding, error) {
	return workflows.Finish(adapter.service, taskID, finished, next)
}

func (adapter commandLineStages) Move(taskID string, stage string, byAgent bool) (domain.WorkflowStanding, error) {
	return workflows.Move(adapter.service, taskID, stage, byAgent)
}

// workflowPullRequests moves the tasks whose pull request opens or is merged,
// apart from the reading that told so: starting an agent takes time.
type workflowPullRequests struct {
	service *workflows.Service
}

func (adapter workflowPullRequests) ObservePullRequest(taskID string, state string) {
	go func() {
		if err := workflows.ObservePullRequest(adapter.service, taskID, state); err != nil {
			slog.Error("following the pull request of a task", "task", taskID, "error", err)
		}
	}()
}
