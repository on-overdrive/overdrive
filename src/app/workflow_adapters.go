package app

import (
	"context"
	"fmt"
	"log/slog"
	"slices"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/agents"
	"github.com/overdrive-app/overdrive/src/features/checks"
	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/features/conversations"
	"github.com/overdrive-app/overdrive/src/features/projects"
	"github.com/overdrive-app/overdrive/src/features/reviews"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/features/teams"
	"github.com/overdrive-app/overdrive/src/features/workflows"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/oneshot"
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

// TakesMessages follows Tell: an agent that runs must tell when it asks for a
// permission, and one that does not must start with a message.
func (adapter workflowAgents) TakesMessages(taskID string) (bool, error) {
	recipient := teams.Recipient{TaskID: taskID}
	agent, found, err := adapter.agents.agentOf(recipient)
	if err != nil || !found {
		return false, err
	}
	if agent.Running {
		return adapter.agents.CanBeTold(recipient), nil
	}
	return adapter.agents.agents.launcher.SupportsPrompt(agent.Agent), nil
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
	if err := adapter.MayWorkAlone(instruction.TaskID); err != nil {
		return err
	}
	return adapter.Tell(instruction)
}

// Choice is how the last session of the agent was started; the settings give
// what it leaves empty.
func (adapter workflowAgents) Choice(taskID string) (workflows.AgentChoice, error) {
	task, err := adapter.agents.tasks.Find(taskID)
	if err != nil {
		return workflows.AgentChoice{}, err
	}
	session, found, err := conversationSessions{repository: adapter.agents.agents.sessions}.LatestSession(taskID, domain.AgentTerminalID(taskID))
	if err != nil || !found {
		return workflows.AgentChoice{ProviderIdentifier: task.ProviderIdentifier}, err
	}
	choice := workflows.AgentChoice{
		ProviderIdentifier: session.ProviderIdentifier, Model: session.Choice.Model, Effort: session.Choice.Effort,
	}
	if session.ModeChosen {
		choice.Mode = session.Mode
	}
	return choice, nil
}

func (adapter workflowAgents) Session(taskID string) (workflows.Session, error) {
	session, found, err := conversationSessions{repository: adapter.agents.agents.sessions}.LatestSession(taskID, domain.AgentTerminalID(taskID))
	if err != nil || !found {
		return workflows.Session{}, err
	}
	if !session.Resumable() {
		return workflows.Session{ID: session.ID}, nil
	}
	return workflows.Session{ID: session.ID, ProviderIdentifier: session.ProviderIdentifier}, nil
}

func (adapter workflowAgents) Busy(taskID string) bool {
	switch adapter.agents.agents.tasks.AgentStatuses(taskID)[domain.AgentTerminalID(taskID)] {
	case domain.TaskStatusRunning, domain.TaskStatusWaitingForInput:
		return true
	default:
		return false
	}
}

// Rest looks at the background commands of the agent too, whose end wakes it.
func (adapter workflowAgents) Rest(taskID string) (workflows.Rest, bool) {
	if adapter.Busy(taskID) || adapter.leadsWork(taskID) {
		return workflows.Rest{}, false
	}
	task, err := adapter.agents.tasks.Find(taskID)
	if err != nil || task.Status == domain.TaskStatusCreating {
		return workflows.Rest{}, false
	}
	runs, err := adapter.Runs(taskID)
	if err != nil {
		return workflows.Rest{}, false
	}
	terminalID := domain.AgentTerminalID(taskID)
	rest := workflows.Rest{Runs: runs, Since: tasks.AgentStatusSince(adapter.tasks, taskID, terminalID)}
	for _, shells := range adapter.agents.agents.conversations.BackgroundShells() {
		rest.InBackground = rest.InBackground || runs && shells.TerminalID == terminalID && len(shells.Shells) > 0
	}
	return rest, true
}

// leadsWork reports whether a task waits for one its agent started, whose
// turns Overdrive reports to it.
func (adapter workflowAgents) leadsWork(taskID string) bool {
	listed, err := adapter.agents.tasks.List()
	if err != nil {
		slog.Warn("listing the tasks led by a task", "task", taskID, "error", err)
		return false
	}
	return slices.ContainsFunc(listed, func(task domain.Task) bool {
		return task.LeadTaskID == taskID && (task.Status == domain.TaskStatusRunning || task.Status == domain.TaskStatusCreating)
	})
}

func (adapter workflowAgents) MayWorkAlone(taskID string) error {
	agent, found, err := adapter.agents.agentOf(teams.Recipient{TaskID: taskID})
	if err != nil {
		return err
	}
	if !found || !agent.Running {
		return failures.New(failures.KindConflict, "the agent does not run: write to it to start it again")
	}
	if reason, paused := adapter.agents.gate.Paused(agent.Agent); paused {
		return workflows.PausedError{Reason: reason}
	}
	return nil
}

func (adapter workflowAgents) Switch(instruction workflows.Instruction, choice workflows.AgentChoice) error {
	return tasks.SwitchAgent(adapter.tasks, tasks.AgentStartRequest{
		TaskID:             instruction.TaskID,
		ProviderIdentifier: choice.ProviderIdentifier,
		Prompt:             instruction.Message,
		StartFresh:         instruction.StartFresh,
		SessionID:          instruction.SessionID,
		Choice:             domain.ModelChoice{Model: choice.Model, Effort: choice.Effort},
		Mode:               choice.Mode,
	})
}

// workflowStandings tells the agents the stage of their task.
type workflowStandings struct {
	repository *workflows.Repository
	settings   workflows.Settings
}

func (adapter workflowStandings) Standing(taskID string) (*domain.WorkflowStanding, error) {
	return workflows.StandingOf(adapter.repository, adapter.settings, taskID)
}

// workflowEntrances puts the tasks created from the factory in their stage.
type workflowEntrances struct {
	repository *workflows.Repository
	publisher  eventbus.Publisher
}

func (adapter workflowEntrances) Enter(taskID string, stage tasks.FactoryStage, agent tasks.AgentStartRequest) error {
	err := workflows.Enter(adapter.repository, workflows.Entrance{
		TaskID: taskID, WorkflowID: stage.WorkflowID, StageID: stage.StageID,
		Agent: workflows.AgentChoice{
			ProviderIdentifier: agent.ProviderIdentifier, Model: agent.Choice.Model, Effort: agent.Choice.Effort, Mode: agent.Mode,
		},
	})
	if err == nil {
		adapter.publisher.Publish(domain.EventWorkflowTaskMoved, domain.WorkflowTaskMovedEvent{TaskID: taskID})
	}
	return err
}

// checkedForge reads the pull request of a branch, for its base.
type checkedForge interface {
	IsConnected(worktreePath string) bool
	Activity(worktreePath string, branch string) (reviews.Activity, error)
}

type reviewsForge struct {
	reviews *reviews.Service
}

func (forge reviewsForge) IsConnected(worktreePath string) bool {
	return reviews.HasForge(forge.reviews, worktreePath)
}

func (forge reviewsForge) Activity(worktreePath string, branch string) (reviews.Activity, error) {
	return reviews.ReadActivity(forge.reviews, worktreePath, branch)
}

// workflowChecks runs the checks of the project of a task in its worktree.
type workflowChecks struct {
	service  *checks.Service
	tasks    *tasks.Repository
	projects *projects.Repository
	forge    checkedForge
	sandbox  checksSandbox
}

func (adapter workflowChecks) Configured(taskID string) (bool, error) {
	task, err := adapter.tasks.Find(taskID)
	if err != nil {
		return false, err
	}
	command, err := adapter.service.Command(task.ProjectID)
	return command != "", err
}

func (adapter workflowChecks) Run(ctx context.Context, taskID string, wanted workflows.WantedChecks) (workflows.CheckOutcome, error) {
	task, err := adapter.tasks.Find(taskID)
	if err != nil {
		return workflows.CheckOutcome{}, err
	}
	sandbox, err := adapter.sandbox.of(task)
	if err != nil {
		return workflows.CheckOutcome{}, err
	}
	outcome, err := checks.Run(ctx, adapter.service, checks.Request{
		ProjectID: task.ProjectID, Directory: task.WorktreePath, Command: wanted.Command,
		LatestBase: wanted.LatestBase, Bases: func() (checks.Candidates, error) { return adapter.basesOf(task, wanted.PullRequest) },
		Sandbox: sandbox,
	})
	return workflows.CheckOutcome{
		Passed: outcome.Passed, Changed: outcome.Changed, Output: outcome.Output, Base: baseStepOf(outcome.Base),
		Unconfined: outcome.Unconfined,
	}, err
}

func baseStepOf(base checks.Base) *workflows.BaseStep {
	if base.Result == "" {
		return nil
	}
	return &workflows.BaseStep{
		Result: workflows.BaseResult(base.Result), Branch: base.Branch, Stale: base.Stale, Files: base.Files, Unpushed: base.Unpushed, Unconfirmed: base.Unconfirmed,
	}
}

// basesOf returns what the branch of a task may be based on, the surest first:
// where its pull request goes, the branch the user compares it with, where it
// started and the base of its project.
func (adapter workflowChecks) basesOf(task domain.Task, hasPullRequest bool) (checks.Candidates, error) {
	activity, err := adapter.forge.Activity(task.WorktreePath, task.Branch)
	if pull := activity.PullRequest; pull != nil && (pull.State == reviews.PullRequestOpen || pull.State == reviews.PullRequestDraft) {
		// Read even when something else of it was not.
		return checks.Candidates{Branches: []string{pull.BaseBranch}, Required: true}, nil
	}
	// Without a connected forge, the pull request is not followed any more, and
	// that it cannot be read says nothing.
	unread := err != nil && adapter.forge.IsConnected(task.WorktreePath)
	if unread && hasPullRequest {
		return checks.Candidates{}, fmt.Errorf("%w: %w", checks.ErrUnknownTarget, err)
	}
	if unread {
		slog.Info("reading the base of a pull request", "task", task.ID, "error", err)
	}
	compared, err := adapter.tasks.ComparisonBases()
	if err != nil {
		return checks.Candidates{}, err
	}
	bases := []string{compared[task.ID], task.StartPoint}
	if project, err := adapter.projects.Find(task.ProjectID); err == nil {
		bases = append(bases, project.BaseBranch)
	}
	return checks.Candidates{Branches: bases}, nil
}

// worktreeChecks stops the checks of the tasks being deleted.
type worktreeChecks struct {
	service *workflows.Service
}

func (adapter worktreeChecks) Stop(taskID string) (resume func()) {
	return workflows.StopChecksOf(adapter.service, taskID)
}

// commandLineStages lets the agents move the tasks through their workflow.
type commandLineStages struct {
	service *workflows.Service
}

func (adapter commandLineStages) Standing(taskID string) (domain.WorkflowStanding, error) {
	return workflows.Standing(adapter.service, taskID)
}

func (adapter commandLineStages) Finish(taskID string, finished string, next string, report string) (domain.WorkflowStanding, error) {
	return workflows.Finish(adapter.service, taskID, finished, next, report)
}

func (adapter commandLineStages) Move(taskID string, stage string, report string, byAgent bool) (domain.WorkflowStanding, error) {
	return workflows.Move(adapter.service, taskID, stage, report, byAgent)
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

// withoutStages hides the tools of the stages from the agents that start
// while the factory is off.
func withoutStages(servers func(string, []string) []agents.MCPServer, settings workflows.Settings) func(string, []string) []agents.MCPServer {
	return func(taskID string, leftOutTools []string) []agents.MCPServer {
		if !workflows.IsEnabled(settings) {
			leftOutTools = append(slices.Clone(leftOutTools), cli.StageTools()...)
		}
		return servers(taskID, leftOutTools)
	}
}

// workflowAssistants are the agents that change a workflow on request, and
// those its stages can choose.
type workflowAssistants struct {
	assistantAgents
}

// Command is that of an agent, with the model and the effort of the request.
func (adapter workflowAssistants) Command(providerIdentifier string, model string, effort string) (oneshot.Command, error) {
	return adapter.commandWith(providerIdentifier, agents.WorkOptions{Model: model, Effort: effort})
}

// Options gives the agents a stage can start with an instruction, as its
// settings do.
func (adapter workflowAssistants) Options() []workflows.AgentOption {
	catalogs := adapter.options.Catalogs()
	options := []workflows.AgentOption{}
	for _, provider := range adapter.options.Providers() {
		if !provider.Installed || provider.Disabled || !provider.SupportsPrompt {
			continue
		}
		catalog := catalogs[provider.Identifier]
		option := workflows.AgentOption{Identifier: provider.Identifier, Models: catalog.Models, Efforts: catalog.Efforts}
		for _, mode := range catalog.Modes {
			option.Modes = append(option.Modes, workflows.ModeOption{Identifier: mode.Identifier, Dangerous: mode.Dangerous})
		}
		options = append(options, option)
	}
	return options
}
