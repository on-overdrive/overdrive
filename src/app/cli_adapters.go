package app

import (
	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/agents"
	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/features/projects"
	"github.com/overdrive-app/overdrive/src/features/schedules"
	"github.com/overdrive-app/overdrive/src/features/tasks"
	"github.com/overdrive-app/overdrive/src/features/terminals"
	"github.com/overdrive-app/overdrive/src/features/worktrees"
)

// The adapters below translate between the ports of the command line and the
// services the frontend uses, so both behave the same.

func commandLinePorts(featureServices *services) cli.Ports {
	return cli.Ports{
		Callers:   commandLineCallers{sessions: featureServices.sessions},
		Questions: commandLineQuestions{broker: featureServices.sandboxBroker},
		Projects:  featureServices.Projects,
		Agents:    commandLineAgents{service: featureServices.Agents},
		Tasks:     commandLineTasks{service: featureServices.Tasks, terminals: featureServices.terminalManager, agents: featureServices.Agents},
		Worktrees: commandLineWorktrees{service: featureServices.Worktrees},
		Schedules: commandLineSchedules{service: featureServices.Schedules},
		Hooks:     commandLineHooks{service: featureServices.Tasks},
		SSH:       commandLineSSH{broker: featureServices.sshBroker},
		Sandbox:   commandLineSandbox{broker: featureServices.sandboxBroker},
		Bots:      commandLineBots{service: featureServices.Bots},
		Activity:  botActivity{service: featureServices.Bots},
		Application: commandLineApplication{
			service: featureServices.ProjectRuns, broker: featureServices.sandboxBroker, sandbox: checksSandbox{paths: featureServices.paths},
		},
		Reviews:    commandLineReviews{service: featureServices.Reviews},
		TaskAgents: taskAgentsOf(featureServices),
		Teams:      featureServices.teams,
		Stages:     commandLineStages{service: featureServices.Workflows},
	}
}

func taskAgentsOf(featureServices *services) commandLineTaskAgents {
	return commandLineTaskAgents{
		tasks:         featureServices.Tasks,
		sessions:      featureServices.sessions,
		terminals:     featureServices.terminalManager,
		conversations: featureServices.Conversations,
		openRequests:  featureServices.openRequests,
		launcher:      agentLauncher{registry: featureServices.agentRegistry},
		bots:          featureServices.Bots,
	}
}

var _ cli.Projects = (*projects.Service)(nil)

type commandLineAgents struct {
	service *agents.Service
}

func (adapter commandLineAgents) List() []cli.Agent {
	available := adapter.service.Providers()
	listed := make([]cli.Agent, len(available))
	for index, agent := range available {
		listed[index] = cli.Agent{
			Identifier:     agent.Identifier,
			DisplayName:    agent.DisplayName,
			Installed:      agent.Installed,
			SupportsPrompt: agent.SupportsPrompt,
		}
	}
	return listed
}

func (adapter commandLineAgents) Sandboxed(identifier string) bool {
	return agents.Sandboxed(adapter.service, identifier, domain.SandboxChoiceDefault)
}

func (adapter commandLineAgents) Default() string {
	return adapter.service.DefaultAgent()
}

type commandLineTasks struct {
	service   *tasks.Service
	terminals *terminals.Manager
	agents    *agents.Service
}

func (adapter commandLineTasks) List() ([]domain.Task, error) {
	return adapter.service.List()
}

func (adapter commandLineTasks) Create(request cli.NewTask) (domain.Task, error) {
	return adapter.service.Create(tasks.CreateRequest{
		ProjectID:                request.ProjectID,
		Title:                    request.Title,
		ProviderIdentifier:       request.ProviderIdentifier,
		ContextProfileIdentifier: request.ContextProfileIdentifier,
		StartPoint:               tasks.StartPoint{Kind: request.StartPointKind, Value: request.StartPointValue},
		BranchName:               request.BranchName,
		Notes:                    request.Notes,
		Prompt:                   request.Prompt,
		WithoutAgent:             request.WithoutAgent,
		Model:                    request.Model,
		Effort:                   request.Effort,
		LeadTaskID:               request.LeadTaskID,
		LeadTerminalID:           request.LeadTerminalID,
		AllowedSetup:             request.AllowedSetup,
	})
}

// StartAgent starts the first agent of a task. A resumed conversation goes
// on with its own model.
func (adapter commandLineTasks) StartAgent(request cli.AgentStart) error {
	return adapter.service.StartAgent(agentStartOf(request))
}

// StartsSandboxed tells no when it does not know, for the user to be asked.
func (adapter commandLineTasks) StartsSandboxed(request cli.AgentStart) bool {
	provider, choice, err := tasks.SandboxOf(adapter.service, agentStartOf(request))
	return err == nil && agents.Sandboxed(adapter.agents, provider, choice)
}

func (adapter commandLineTasks) SetupScript(projectID string) (string, error) {
	return tasks.SetupScript(adapter.service, projectID)
}

func agentStartOf(request cli.AgentStart) tasks.AgentStartRequest {
	start := tasks.AgentStartRequest{
		TaskID:             request.TaskID,
		TerminalID:         domain.AgentTerminalID(request.TaskID),
		ProviderIdentifier: request.ProviderIdentifier,
		Prompt:             request.Prompt,
		Resume:             request.Resume,
	}
	if !request.Resume {
		start.Choice = domain.ModelChoice{Model: request.Model, Effort: request.Effort}
	}
	return start
}

func (adapter commandLineTasks) AgentRunning(taskID string) bool {
	return terminalRunner{manager: adapter.terminals}.IsRunning(domain.AgentTerminalID(taskID))
}

func (adapter commandLineTasks) Stop(taskID string) error {
	return adapter.service.Stop(taskID)
}

func (adapter commandLineTasks) Rename(taskID string, title string) (domain.Task, error) {
	return adapter.service.Rename(taskID, title)
}

func (adapter commandLineTasks) Delete(taskID string, deleteBranch bool, force bool) error {
	return adapter.service.Delete(tasks.DeleteRequest{TaskID: taskID, DeleteBranch: deleteBranch, Force: force})
}

type commandLineWorktrees struct {
	service *worktrees.Service
}

func (adapter commandLineWorktrees) List(repositoryPath string) ([]cli.ListedWorktree, error) {
	listed, err := adapter.service.List(repositoryPath)
	result := make([]cli.ListedWorktree, len(listed))
	for index, worktree := range listed {
		result[index] = cli.ListedWorktree{Path: worktree.Path, Head: worktree.Head, Branch: worktree.Branch}
	}
	return result, err
}

func (adapter commandLineWorktrees) Branches(repositoryPath string) ([]cli.Branch, error) {
	branches, err := adapter.service.Branches(repositoryPath)
	result := make([]cli.Branch, len(branches))
	for index, branch := range branches {
		result[index] = cli.Branch(branch)
	}
	return result, err
}

type commandLineSchedules struct {
	service *schedules.Service
}

func (adapter commandLineSchedules) List() ([]cli.Schedule, error) {
	listed, err := adapter.service.List()
	result := make([]cli.Schedule, len(listed))
	for index, schedule := range listed {
		result[index] = commandLineScheduleOf(schedule)
	}
	return result, err
}

func (adapter commandLineSchedules) Save(schedule cli.Schedule) (cli.Schedule, error) {
	saved, err := adapter.service.Save(schedules.Schedule{
		ID:                       schedule.ID,
		ProjectID:                schedule.ProjectID,
		Title:                    schedule.Title,
		Prompt:                   schedule.Prompt,
		ProviderIdentifier:       schedule.ProviderIdentifier,
		ContextProfileIdentifier: schedule.ContextProfileIdentifier,
		Recurrence: schedules.Recurrence{
			Kind:      schedules.RecurrenceKind(schedule.Recurrence),
			At:        schedule.At,
			TimeOfDay: schedule.TimeOfDay,
			Weekdays:  schedule.Weekdays,
		},
	})
	return commandLineScheduleOf(saved), err
}

func (adapter commandLineSchedules) SetEnabled(id string, enabled bool) error {
	return adapter.service.SetEnabled(id, enabled)
}

func (adapter commandLineSchedules) RunNow(id string) error {
	return adapter.service.RunNow(id)
}

func (adapter commandLineSchedules) Delete(id string) error {
	return adapter.service.Delete(id)
}

func commandLineScheduleOf(schedule schedules.Schedule) cli.Schedule {
	return cli.Schedule{
		ID:                       schedule.ID,
		ProjectID:                schedule.ProjectID,
		Title:                    schedule.Title,
		Prompt:                   schedule.Prompt,
		ProviderIdentifier:       schedule.ProviderIdentifier,
		ContextProfileIdentifier: schedule.ContextProfileIdentifier,
		Recurrence:               string(schedule.Recurrence.Kind),
		At:                       schedule.Recurrence.At,
		TimeOfDay:                schedule.Recurrence.TimeOfDay,
		Weekdays:                 schedule.Recurrence.Weekdays,
		Enabled:                  schedule.Enabled,
		NextRunAt:                schedule.NextRunAt,
		LastRunAt:                schedule.LastRunAt,
		LastTaskID:               schedule.LastTaskID,
		LastError:                schedule.LastError,
	}
}

type commandLineHooks struct {
	service *tasks.Service
}

func (adapter commandLineHooks) WorktreeHooks() (cli.WorktreeHooks, error) {
	hooks, err := adapter.service.WorktreeHooks()
	return cli.WorktreeHooks(hooks), err
}

func (adapter commandLineHooks) SetWorktreeHook(projectID string, script string) error {
	return adapter.service.SetWorktreeHook(projectID, script)
}
