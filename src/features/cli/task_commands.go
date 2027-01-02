package cli

import (
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Start point kinds, the same as those the tasks feature accepts.
const (
	startPointBase           = "base"
	startPointRevision       = "revision"
	startPointExistingBranch = "existingBranch"
)

// Waiting for a worktree includes its setup script.
const (
	preparationPollInterval = 200 * time.Millisecond
	preparationTimeout      = 30 * time.Minute
)

func (operation *commands) listTasks(current *call) (any, error) {
	project := current.flags.String("project", "", "")
	if err := current.parse(0); err != nil {
		return nil, err
	}
	tasks, err := operation.ports.Tasks.List()
	if err != nil || *project == "" {
		return tasks, err
	}
	found, err := operation.findProject(current, *project)
	if err != nil {
		return nil, err
	}
	matching := []domain.Task{}
	for _, task := range tasks {
		if task.ProjectID == found.ID {
			matching = append(matching, task)
		}
	}
	return matching, nil
}

func (operation *commands) showTask(current *call) (any, error) {
	if err := current.parse(1); err != nil {
		return nil, err
	}
	return operation.findTask(current, current.positional(0))
}

// taskFlags are the flags `task create` and `worktree create` share.
type taskFlags struct {
	project, title, branch, from, existingBranch *string
}

func declareTaskFlags(current *call) taskFlags {
	return taskFlags{
		project:        current.flags.String("project", "", ""),
		title:          current.flags.String("title", "", ""),
		branch:         current.flags.String("branch", "", ""),
		from:           current.flags.String("from", "", ""),
		existingBranch: current.flags.String("existing-branch", "", ""),
	}
}

// newTask resolves the project and the start point of the flags.
//
// A task created by an agent in another project, without a branch of its
// own, works on the branch of the agent's task: the change spans both
// projects, and Overdrive shows their workspaces together.
func (operation *commands) newTask(current *call, flags taskFlags) (NewTask, error) {
	request := NewTask{Title: *flags.title, BranchName: *flags.branch, StartPointKind: startPointBase}
	switch {
	case *flags.from != "" && *flags.existingBranch != "":
		return request, usage(current.name + ": choose --from or --existing-branch")
	case *flags.from != "":
		request.StartPointKind, request.StartPointValue = startPointRevision, *flags.from
	case *flags.existingBranch != "":
		request.StartPointKind, request.StartPointValue = startPointExistingBranch, *flags.existingBranch
	}
	project, err := operation.findProject(current, *flags.project)
	if err != nil {
		return request, err
	}
	request.ProjectID = project.ID
	if request.BranchName == "" && *flags.existingBranch == "" {
		request.BranchName = operation.linkedBranch(current, project)
	}
	if strings.TrimSpace(request.Title) == "" {
		request.Title = firstNonEmpty(request.BranchName, *flags.existingBranch)
	}
	if strings.TrimSpace(request.Title) == "" {
		return request, usage(current.name + ": give --title")
	}
	return request, nil
}

// linkedBranch is the branch of the agent's task running the command when
// it works in its own worktree of another project; empty otherwise.
func (operation *commands) linkedBranch(current *call, project domain.Project) string {
	if current.invocation.TaskID == "" {
		return ""
	}
	caller, err := operation.findTask(current, current.invocation.TaskID)
	if err != nil || caller.IsMain() || caller.ProjectID == project.ID {
		return ""
	}
	return caller.Branch
}

// joinTeam has the agent running the command lead the new task. A team has
// one lead: what a member starts answers to that lead too. A bot leads none,
// or every turn of the tasks it starts would wake it.
func (operation *commands) joinTeam(current *call, request *NewTask) error {
	taskID := current.invocation.TaskID
	if taskID == "" || request.WithoutAgent || (operation.ports.Bots != nil && operation.ports.Bots.IsBot(taskID)) {
		return nil
	}
	caller, err := operation.findTask(current, taskID)
	if err != nil {
		return err
	}
	request.LeadTaskID, request.LeadTerminalID = caller.ID, current.invocation.AgentID
	if caller.LeadTaskID != "" {
		request.LeadTaskID, request.LeadTerminalID = caller.LeadTaskID, caller.LeadTerminalID
	}
	return nil
}

func (operation *commands) createTask(current *call) (any, error) {
	flags := declareTaskFlags(current)
	agent := current.flags.String("agent", "", "")
	prompt := current.flags.String("prompt", "", "")
	notes := current.flags.String("notes", "", "")
	profile := current.flags.String("profile", "", "")
	withoutAgent := current.flags.Bool("no-agent", false, "")
	wait := current.flags.Bool("wait", false, "")
	model := current.flags.String("model", "", "")
	effort := current.flags.String("effort", "", "")
	if err := current.parse(0); err != nil {
		return nil, err
	}
	request, err := operation.newTask(current, flags)
	if err != nil {
		return nil, err
	}
	request.Notes, request.Prompt = current.text(*notes), current.text(*prompt)
	request.ContextProfileIdentifier, request.WithoutAgent = *profile, *withoutAgent
	request.Model, request.Effort = *model, *effort
	if request.WithoutAgent && request.Prompt != "" {
		return nil, usage("task create: --no-agent takes no --prompt")
	}
	if request.ProviderIdentifier, err = operation.chooseAgent(current, *agent); err != nil {
		return nil, err
	}
	if err := operation.checkPrompt(request.ProviderIdentifier, request.Prompt); err != nil {
		return nil, err
	}
	if err := operation.joinTeam(current, &request); err != nil {
		return nil, err
	}
	return operation.create(current, request, *wait)
}

// createWorktree creates a task without an agent and waits for its worktree,
// so its path can be used right away.
func (operation *commands) createWorktree(current *call) (any, error) {
	flags := declareTaskFlags(current)
	if err := current.parse(0); err != nil {
		return nil, err
	}
	request, err := operation.newTask(current, flags)
	if err != nil {
		return nil, err
	}
	request.WithoutAgent = true
	// A task records an agent even when none starts.
	if request.ProviderIdentifier, err = operation.chooseAgent(current, ""); err != nil {
		if request.ProviderIdentifier = operation.installedAgent(); request.ProviderIdentifier == "" {
			return nil, err
		}
	}
	return operation.create(current, request, true)
}

func (operation *commands) create(current *call, request NewTask, wait bool) (any, error) {
	if err := operation.askBeforeCreation(current, &request); err != nil {
		return nil, err
	}
	task, err := operation.ports.Tasks.Create(request)
	if err != nil || !wait {
		return task, err
	}
	return operation.waitForPreparation(current, task.ID)
}

// askBeforeCreation asks the user before a task runs something freer than the
// agent that creates it: the setup script of its worktree, which may run what
// that agent wrote, or an agent without a sandbox.
func (operation *commands) askBeforeCreation(current *call, request *NewTask) error {
	if !current.caller.Confined {
		return nil
	}
	setup, err := operation.ports.Tasks.SetupScript(request.ProjectID)
	if err != nil {
		return err
	}
	request.AllowedSetup = &setup
	if setup != "" {
		project, err := operation.findProject(current, request.ProjectID)
		if err != nil {
			return err
		}
		question := Question{Action: actionSetup, Subject: project.Name, ProjectID: project.ID, Detail: setup}
		if err := operation.askWhenConfined(current, question); err != nil {
			return err
		}
	}
	if request.WithoutAgent || operation.ports.Agents.Sandboxed(request.ProviderIdentifier) {
		return nil
	}
	return operation.askBeforeAgent(current, request.ProviderIdentifier, request.ProjectID, request.Prompt)
}

func (operation *commands) askBeforeAgent(current *call, identifier string, projectID string, prompt string) error {
	name := identifier
	if agent, found := operation.findAgent(identifier); found {
		name = agent.DisplayName
	}
	return operation.askWhenConfined(current, Question{Action: actionAgent, Subject: name, ProjectID: projectID, Detail: prompt})
}

// startAgent starts the agent of a task, once the user agrees when it would run
// freer than the agent that asks.
func (operation *commands) startAgent(current *call, task domain.Task, request AgentStart) (any, error) {
	if current.caller.Confined && !operation.ports.Tasks.AgentRunning(task.ID) && !operation.ports.Tasks.StartsSandboxed(request) {
		identifier := firstNonEmpty(request.ProviderIdentifier, task.ProviderIdentifier)
		if err := operation.askBeforeAgent(current, identifier, task.ProjectID, request.Prompt); err != nil {
			return nil, err
		}
	}
	if err := operation.ports.Tasks.StartAgent(request); err != nil {
		return nil, err
	}
	return done{OK: true}, nil
}

// waitForPreparation returns the task once it is no longer being created.
func (operation *commands) waitForPreparation(current *call, taskID string) (domain.Task, error) {
	ticker := time.NewTicker(preparationPollInterval)
	defer ticker.Stop()
	timeout := time.After(preparationTimeout)
	for {
		task, err := operation.findTask(current, taskID)
		switch {
		case err != nil:
			return task, err
		case task.Status == domain.TaskStatusFailed:
			return task, failures.New(failures.KindConflict, "preparing task "+task.ID+" failed: open it in Overdrive to see why")
		case task.Status != domain.TaskStatusCreating:
			return task, nil
		}
		select {
		case <-current.operationContext.Done():
			return task, current.operationContext.Err()
		case <-timeout:
			return task, failures.New(failures.KindConflict, "task "+task.ID+" is still being prepared")
		case <-ticker.C:
		}
	}
}

// chooseAgent returns the agent asked for, else the agent of the task running
// the command, else the default agent of the settings.
func (operation *commands) chooseAgent(current *call, asked string) (string, error) {
	identifier := asked
	if identifier == "" && current.invocation.TaskID != "" {
		if task, err := operation.findTask(current, current.invocation.TaskID); err == nil {
			identifier = task.ProviderIdentifier
		}
	}
	if identifier == "" {
		identifier = operation.ports.Agents.Default()
	}
	if identifier == "" {
		return "", usage(current.name + ": choose an agent with --agent (see `agent list`)")
	}
	if _, found := operation.findAgent(identifier); !found {
		return "", failures.New(failures.KindNotFound, "unknown agent "+identifier)
	}
	return identifier, nil
}

// installedAgent returns the first installed agent, or an empty identifier.
func (operation *commands) installedAgent() string {
	for _, agent := range operation.ports.Agents.List() {
		if agent.Installed {
			return agent.Identifier
		}
	}
	return ""
}

func (operation *commands) findAgent(identifier string) (Agent, bool) {
	for _, agent := range operation.ports.Agents.List() {
		if agent.Identifier == identifier {
			return agent, true
		}
	}
	return Agent{}, false
}

// checkPrompt refuses a prompt the agent would silently drop.
func (operation *commands) checkPrompt(identifier string, prompt string) error {
	if agent, found := operation.findAgent(identifier); prompt != "" && found && !agent.SupportsPrompt {
		return failures.New(failures.KindInvalidInput, identifier+" takes no prompt; a custom agent needs {prompt} in its command")
	}
	return nil
}

func (operation *commands) startTask(current *call) (any, error) {
	agent := current.flags.String("agent", "", "")
	prompt := current.flags.String("prompt", "", "")
	model := current.flags.String("model", "", "")
	effort := current.flags.String("effort", "", "")
	if err := current.parse(1); err != nil {
		return nil, err
	}
	task, err := operation.findTask(current, current.positional(0))
	if err != nil {
		return nil, err
	}
	request := AgentStart{TaskID: task.ID, ProviderIdentifier: *agent, Prompt: current.text(*prompt), Model: *model, Effort: *effort}
	if request.Prompt != "" {
		// A running agent is left alone, so the prompt would be lost.
		if operation.ports.Tasks.AgentRunning(task.ID) {
			return nil, failures.New(failures.KindConflict, "the agent of this task is already running: write to it with `task send`")
		}
		if err := operation.checkPrompt(firstNonEmpty(*agent, task.ProviderIdentifier), request.Prompt); err != nil {
			return nil, err
		}
	}
	return operation.startAgent(current, task, request)
}

func (operation *commands) resumeTask(current *call) (any, error) {
	prompt := current.flags.String("prompt", "", "")
	if err := current.parse(1); err != nil {
		return nil, err
	}
	task, err := operation.findTask(current, current.positional(0))
	if err != nil {
		return nil, err
	}
	request := AgentStart{TaskID: task.ID, Prompt: current.text(*prompt), Resume: true}
	if request.Prompt != "" {
		if operation.ports.Tasks.AgentRunning(task.ID) {
			return nil, failures.New(failures.KindConflict, "the agent of this task is already running: write to it with `task send`")
		}
		if err := operation.checkPrompt(task.ProviderIdentifier, request.Prompt); err != nil {
			return nil, err
		}
	}
	return operation.startAgent(current, task, request)
}

func (operation *commands) stopTask(current *call) (any, error) {
	terminal := current.flags.String("terminal", "", "")
	if err := current.parse(1); err != nil {
		return nil, err
	}
	task, err := operation.findTask(current, current.positional(0))
	if err != nil {
		return nil, err
	}
	if *terminal != "" {
		agent, err := operation.agentOf(current, task, *terminal, "")
		if err != nil {
			return nil, err
		}
		return done{OK: true}, operation.ports.TaskAgents.Stop(agent)
	}
	return done{OK: true}, operation.ports.Tasks.Stop(task.ID)
}

func (operation *commands) renameTask(current *call) (any, error) {
	if err := current.parse(2); err != nil {
		return nil, err
	}
	if len(current.positionals) != 2 {
		return nil, usage("task rename: give the task and its new title")
	}
	task, err := operation.findTask(current, current.positional(0))
	if err != nil {
		return nil, err
	}
	return operation.ports.Tasks.Rename(task.ID, current.positional(1))
}

func (operation *commands) deleteTask(current *call) (any, error) {
	deleteBranch := current.flags.Bool("delete-branch", false, "")
	force := current.flags.Bool("force", false, "")
	if err := current.parse(1); err != nil {
		return nil, err
	}
	// Never the current task by default: deleting is not undone.
	if current.positional(0) == "" {
		return nil, usage(current.name + ": name the task")
	}
	task, err := operation.findTask(current, current.positional(0))
	if err != nil {
		return nil, err
	}
	return done{OK: true}, operation.ports.Tasks.Delete(task.ID, *deleteBranch, *force)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
