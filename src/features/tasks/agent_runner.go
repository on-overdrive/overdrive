package tasks

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

// Session discovery polls the agent's own records until the session it
// started is found.
const (
	discoveryFastInterval = 2 * time.Second
	discoveryFastDuration = 30 * time.Second
	discoverySlowInterval = 10 * time.Second
	discoveryTimeout      = 5 * time.Minute
	// discoveryClockMargin tolerates agents recording their start slightly
	// before the process is reported started.
	discoveryClockMargin = 5 * time.Second
)

// generatedFileMode is that of the files a provider needs.
const generatedFileMode = 0o644

// AgentStartRequest names the agent to run: its task, its terminal (and
// pane), and its provider, empty for the agent of the task.
type AgentStartRequest struct {
	TaskID             string `json:"taskId"`
	TerminalID         string `json:"terminalId"`
	ProviderIdentifier string `json:"providerIdentifier"`
	// Resume continues the last session of this agent when it can.
	Resume bool `json:"resume"`
	// SessionID, with Resume, continues that session of the task instead of
	// the last one.
	SessionID string `json:"sessionId"`
	// StartFresh, with Resume, starts a new session in place of the one
	// Resume would continue, given a digest of it when the user wants one.
	StartFresh bool `json:"startFresh"`
	// Prompt is the first instruction of a new session; only the backend sets
	// it.
	Prompt string `json:"-"`
	// Work is what starts the agent; a resumed session keeps its own. Only the
	// backend sets it.
	Work domain.AgentWork `json:"-"`
	// Choice is the model chosen for the agent; a resumed session keeps its
	// own. Only the backend sets it.
	Choice domain.ModelChoice `json:"-"`
	// Account is the Claude account of a new session, when the user chose
	// one; nil keeps the one of the project, empty runs the default one. A
	// resumed session keeps its own.
	Account *string `json:"account,omitempty"`
	// Sandbox runs the agent in a sandbox or out of it; the default keeps a
	// resumed session as it ran, and a new one as the options of its agent say.
	Sandbox domain.SandboxChoice `json:"sandbox"`
	// Mode is the permission mode chosen for the agent; empty keeps the one
	// chosen for a resumed session, or else the one of the options.
	Mode string `json:"mode,omitempty"`
	// Model and Effort are those the agent runs with now, which a restart
	// keeps; empty keeps those the resumed session started with.
	Model  string `json:"model,omitempty"`
	Effort string `json:"effort,omitempty"`
	// Configured takes Choice and Mode as they are, even empty, in place of
	// those of the resumed session. Only the backend sets it.
	Configured bool `json:"-"`
}

// stoppedExitCode is the exit code of a process the user or the application
// stopped, as terminals.StoppedExitCode: a stop, not a failure.
const stoppedExitCode = -1

// runningAgent is an agent whose process runs.
type runningAgent struct {
	taskID             string
	sessionID          string
	providerIdentifier string
	startedAt          time.Time
	// unattended tells an agent in the first turn a schedule gave it: what
	// comes next is asked by the user.
	unattended bool
}

// Start runs the first agent of the task in a new session.
func (orchestrator *Orchestrator) Start(taskID string) error {
	return orchestrator.StartAgent(AgentStartRequest{TaskID: taskID, TerminalID: domain.AgentTerminalID(taskID)})
}

// Resume continues the last session of the first agent of the task when it
// can, otherwise it starts a new session.
func (orchestrator *Orchestrator) Resume(taskID string) error {
	return orchestrator.StartAgent(AgentStartRequest{TaskID: taskID, TerminalID: domain.AgentTerminalID(taskID), Resume: true})
}

// Stop ends every agent of the task.
func (orchestrator *Orchestrator) Stop(taskID string) error {
	for _, terminalID := range orchestrator.runningAgentsOf(taskID) {
		if err := orchestrator.dependencies.Terminals.Close(terminalID); err != nil {
			return err
		}
	}
	return nil
}

// StartAgent runs an agent in a terminal of a task: the first agent, or
// another one opened in its own tab. A task without a provider takes the
// provider of its first agent.
func (orchestrator *Orchestrator) StartAgent(request AgentStartRequest) error {
	unlock := orchestrator.lockTask(request.TaskID)
	defer unlock()

	terminalID := request.TerminalID
	if terminalID == "" {
		terminalID = domain.AgentTerminalID(request.TaskID)
	}
	if !domain.IsAgentTerminal(request.TaskID, terminalID) {
		return failures.New(failures.KindInvalidInput, "an agent runs in an agent terminal of its task")
	}
	if orchestrator.dependencies.Terminals.IsRunning(terminalID) {
		return nil
	}
	// A finished agent leaves its terminal behind, with its last output.
	_ = orchestrator.dependencies.Terminals.Close(terminalID)

	task, err := orchestrator.dependencies.Repository.Find(request.TaskID)
	if err != nil {
		return err
	}
	if task.WorktreePath == "" {
		return failures.New(failures.KindConflict, "the worktree of the task is not ready")
	}
	providerIdentifier := request.ProviderIdentifier
	if providerIdentifier == "" {
		providerIdentifier = task.ProviderIdentifier
	}
	if providerIdentifier == "" {
		return failures.New(failures.KindInvalidInput, "choose an agent for this workspace")
	}
	if task.ProviderIdentifier == "" {
		task.ProviderIdentifier = providerIdentifier
		task.UpdatedAt = time.Now()
		if err := orchestrator.dependencies.Repository.Save(task); err != nil {
			return err
		}
		orchestrator.publishTask(task)
	}
	project, err := orchestrator.dependencies.Projects.Find(task.ProjectID)
	if err != nil {
		return err
	}

	if err := gitcommand.RequireUnlinked(task.WorktreePath); err != nil {
		return failures.Wrap(failures.KindConflict, "the agent cannot start in its worktree: "+readableError(err), err)
	}
	extras := orchestrator.extrasOf(project.ID)
	contextFile, err := orchestrator.writeContext(task, project, extras.ContextProfile)
	if err != nil {
		return err
	}
	work, choice := orchestrator.workOf(request, terminalID, providerIdentifier)
	if model := strings.TrimSpace(request.Model); model != "" {
		// The user may have switched the model since the session started.
		choice = domain.ModelChoice{Model: model, Effort: request.Effort}
	}
	if request.Work == domain.AgentWorkUser && extras.found && request.Choice == (domain.ModelChoice{}) {
		// An agent of a bot, resumed with the application or from its folder,
		// runs as the bot is set up now.
		work, choice = domain.AgentWorkBot, extras.Choice
	}
	if request.Work == domain.AgentWorkBot && request.Choice == (domain.ModelChoice{}) {
		choice = extras.Choice
	}
	sandbox := orchestrator.sandboxOf(request, terminalID, providerIdentifier)
	hookEnvironment := orchestrator.dependencies.Hooks.Environment(task.ID, terminalID)
	savings := orchestrator.TokenSavings()
	specification := AgentSpecification{
		TaskID:                 task.ID,
		WorkingDirectory:       task.WorktreePath,
		ContextFile:            contextFile,
		HookExecutable:         orchestrator.dependencies.HookExecutable,
		HookEnvironment:        hookEnvironment,
		Proof:                  domain.NewAgentProof(),
		Prompt:                 request.Prompt,
		AutoCompactPercentage:  savings.AutoCompactPercentage,
		LeaveOutOverdriveTools: savings.LeaveOutOverdriveTools,
		LeftOutOverdriveTools:  append(slices.Clone(savings.LeftOutOverdriveTools), extras.LeftOutOverdriveTools...),
		MCPServers:             extras.MCPServers,
		Work:                   work,
		Choice:                 choice,
		Account:                project.ClaudeAccount,
		Sandbox:                sandbox,
		Mode:                   orchestrator.modeOf(request, terminalID, providerIdentifier),
	}
	if request.Account != nil {
		specification.Account = *request.Account
	}
	// The session records the account it runs with, so that it resumes with it
	// whatever becomes the default.
	if accounts := orchestrator.dependencies.Accounts; accounts != nil {
		specification.Account = accounts.Resolve(specification.Account)
	}

	command, resumed, err := orchestrator.agentCommand(task, terminalID, providerIdentifier, specification, request)
	if err != nil {
		return err
	}
	if err := orchestrator.writeGeneratedFiles(task, project, command.Files); err != nil {
		return err
	}

	if resumed != nil && request.Configured {
		resumed.Choice = choice
	}
	session, err := orchestrator.recordSession(task.ID, terminalID, providerIdentifier, specification, command, resumed)
	if err != nil {
		return err
	}

	// Its first command may come at once.
	if err := orchestrator.dependencies.Sessions.SetProof(session.ID, specification.Proof); err != nil {
		_ = orchestrator.dependencies.Sessions.End(session.ID, time.Now(), stoppedExitCode)
		return err
	}
	environment := withEnvironment(hookEnvironment, command.Environment)
	err = orchestrator.dependencies.Terminals.Start(TerminalStart{
		TerminalID:       terminalID,
		TaskID:           task.ID,
		Role:             domain.TerminalRoleAgent,
		Title:            task.Title,
		Command:          command.Arguments,
		WorkingDirectory: task.WorktreePath,
		Environment:      withEnvironment(environment, map[string]string{domain.AgentProofVariable: specification.Proof}),
		Confinement:      command.Confinement,
	})
	if err != nil {
		_ = orchestrator.dependencies.Sessions.End(session.ID, time.Now(), -1)
		return failures.Wrap(failures.KindExecutableMissing, "could not start the agent: "+readableError(err), err)
	}

	orchestrator.mutex.Lock()
	orchestrator.runningAgents[terminalID] = runningAgent{
		taskID: task.ID, sessionID: session.ID, providerIdentifier: providerIdentifier,
		startedAt: session.StartedAt, unattended: request.Work == domain.AgentWorkSchedule,
	}
	orchestrator.mutex.Unlock()
	orchestrator.noteRunningAgents()
	orchestrator.SetAgentStatus(task.ID, terminalID, domain.TaskStatusIdle)
	orchestrator.publishSession(task.ID)

	if session.ProviderSessionIdentifier == "" {
		go orchestrator.discoverSession(task, session)
	}
	return nil
}

// workOf is what an agent starts for, and the model chosen for it. A session resumed, or replaced by a new
// one, keeps its own: another model would send its conversation again.
func (orchestrator *Orchestrator) workOf(request AgentStartRequest, terminalID string, providerIdentifier string) (domain.AgentWork, domain.ModelChoice) {
	if request.Work != domain.AgentWorkUser || !request.Resume {
		return request.Work, request.Choice
	}
	session, err := orchestrator.sessionToResume(request.TaskID, terminalID, request.SessionID)
	if err != nil || session.ProviderIdentifier != providerIdentifier {
		return domain.AgentWorkUser, request.Choice
	}
	if request.Configured {
		return session.Work, request.Choice
	}
	return session.Work, session.Choice
}

// sandboxOf is whether the agent runs in a sandbox: as asked, or else as the
// session it resumes ran.
func (orchestrator *Orchestrator) sandboxOf(request AgentStartRequest, terminalID string, providerIdentifier string) domain.SandboxChoice {
	if request.Sandbox != domain.SandboxChoiceDefault || !request.Resume {
		return request.Sandbox
	}
	session, err := orchestrator.sessionToResume(request.TaskID, terminalID, request.SessionID)
	if err != nil || session.ProviderIdentifier != providerIdentifier {
		return domain.SandboxChoiceDefault
	}
	return session.Sandbox
}

// SandboxOf returns the provider an agent would start with, and whether in a
// sandbox, as the request and the session it resumes say. It is a package
// function, so that it does not cross the Wails bridge.
func SandboxOf(service *Service, request AgentStartRequest) (string, domain.SandboxChoice, error) {
	task, err := service.orchestrator.dependencies.Repository.Find(request.TaskID)
	if err != nil {
		return "", domain.SandboxChoiceDefault, err
	}
	provider := request.ProviderIdentifier
	if provider == "" {
		provider = task.ProviderIdentifier
	}
	return provider, service.orchestrator.sandboxOf(request, request.TerminalID, provider), nil
}

// RunningConversation is an agent whose process runs, and the conversation it
// holds.
type RunningConversation struct {
	TaskID             string
	TerminalID         string
	ProviderIdentifier string
	Conversation       string
	StartedAt          time.Time
	// Unattended tells an agent in the first turn a schedule gave it.
	Unattended bool
}

// RunningConversations lists the agents that run, with their conversations.
func (orchestrator *Orchestrator) RunningConversations() []RunningConversation {
	orchestrator.mutex.Lock()
	running := maps.Clone(orchestrator.runningAgents)
	orchestrator.mutex.Unlock()
	conversations := make([]RunningConversation, 0, len(running))
	for terminalID, agent := range running {
		session, err := orchestrator.dependencies.Sessions.Find(agent.sessionID)
		if err != nil {
			continue
		}
		startedAt := agent.startedAt
		if startedAt.IsZero() {
			startedAt = session.StartedAt
		}
		conversations = append(conversations, RunningConversation{
			TaskID: agent.taskID, TerminalID: terminalID, ProviderIdentifier: agent.providerIdentifier,
			Conversation: session.ProviderSessionIdentifier, StartedAt: startedAt, Unattended: agent.unattended,
		})
	}
	return conversations
}

// agentCommand returns the command of the agent and, when it continues a
// session, that session.
func (orchestrator *Orchestrator) agentCommand(task domain.Task, terminalID string, providerIdentifier string, specification AgentSpecification, request AgentStartRequest) (AgentCommand, *domain.AgentSession, error) {
	launcher := orchestrator.dependencies.Agents
	if request.Resume && launcher.SupportsResume(providerIdentifier) {
		session, err := orchestrator.sessionToResume(task.ID, terminalID, request.SessionID)
		resumable := err == nil && session.ProviderIdentifier == providerIdentifier && session.ProviderSessionIdentifier != ""
		// The user, or the token savings, may rather start a new session than
		// resume a costly one.
		if resumable && (request.StartFresh || orchestrator.resumeCostOf(session, time.Now()).Action == ResumePolicyStartFresh) {
			if specification.Prompt == "" {
				specification.Prompt = orchestrator.freshPrompt(task, session)
			}
			command, err := launcher.Launch(providerIdentifier, specification)
			return command, nil, err
		}
		if resumable {
			// Claude Code continues a conversation only with the account that
			// began it.
			specification.Account = session.Account
			command, err := launcher.Resume(providerIdentifier, specification, session.ProviderSessionIdentifier)
			return command, &session, err
		}
		if request.SessionID != "" {
			return AgentCommand{}, nil, failures.New(failures.KindConflict, "this session cannot be resumed")
		}
	}
	command, err := launcher.Launch(providerIdentifier, specification)
	return command, nil, err
}

// recordSession records the run: a new session, or the resumed one running
// again, in the terminal it now runs in, so a conversation keeps one entry.
func (orchestrator *Orchestrator) recordSession(taskID string, terminalID string, providerIdentifier string, specification AgentSpecification, command AgentCommand, resumed *domain.AgentSession) (domain.AgentSession, error) {
	now := time.Now()
	if resumed != nil && resumed.ProviderSessionIdentifier == command.SessionIdentifier {
		session := *resumed
		session.TerminalID, session.StartedAt, session.EndedAt, session.ExitCode = terminalID, now, nil, nil
		session.Sandbox = domain.SandboxChoiceOf(command.Sandboxed)
		session.Mode, session.ModeChosen = command.Mode, specification.Mode != ""
		return session, orchestrator.dependencies.Sessions.Reopen(session)
	}
	session := domain.AgentSession{
		ID:                        domain.NewIdentifier(),
		TaskID:                    taskID,
		TerminalID:                terminalID,
		ProviderIdentifier:        providerIdentifier,
		ProviderSessionIdentifier: command.SessionIdentifier,
		StartedAt:                 now,
		Work:                      specification.Work,
		Choice:                    specification.Choice,
		Account:                   specification.Account,
		Sandbox:                   domain.SandboxChoiceOf(command.Sandboxed),
		Mode:                      command.Mode,
		ModeChosen:                specification.Mode != "",
	}
	return session, orchestrator.dependencies.Sessions.Start(session)
}

// sessionToResume is the session asked for, which must belong to the task,
// or else the last session of the agent.
func (orchestrator *Orchestrator) sessionToResume(taskID string, terminalID string, sessionID string) (domain.AgentSession, error) {
	sessions := orchestrator.dependencies.Sessions
	if sessionID == "" {
		return sessions.LatestForAgent(taskID, terminalID)
	}
	session, err := sessions.Find(sessionID)
	if err != nil {
		return domain.AgentSession{}, err
	}
	if session.TaskID != taskID {
		return domain.AgentSession{}, failures.New(failures.KindInvalidInput, "the session belongs to another task")
	}
	return session, nil
}

// startExtras are the extras of a project, and whether it asks for any.
type startExtras struct {
	AgentExtras
	found bool
}

func (orchestrator *Orchestrator) extrasOf(projectID string) startExtras {
	if orchestrator.dependencies.Extras == nil {
		return startExtras{}
	}
	extras, found := orchestrator.dependencies.Extras.ExtrasOf(projectID)
	return startExtras{AgentExtras: extras, found: found}
}

// writeContext writes the context of a task, with the profile given or else
// the profile of the task.
func (orchestrator *Orchestrator) writeContext(task domain.Task, project domain.Project, profileIdentifier string) (string, error) {
	contexts := orchestrator.dependencies.Contexts
	taskContext, err := contexts.TaskContext(task.ID)
	if err != nil {
		return "", err
	}
	var profile *domain.ContextProfile
	if profileIdentifier == "" {
		profileIdentifier = task.ContextProfileIdentifier
	}
	if profileIdentifier != "" {
		profile, _ = contexts.Profile(profileIdentifier)
	}
	return contexts.WriteContext(task.WorktreePath, ContextRendering{
		TaskTitle:      task.Title,
		Branch:         task.Branch,
		BaseBranch:     project.BaseBranch,
		Profile:        profile,
		TaskContext:    taskContext,
		OtherProjects:  orchestrator.linkableProjects(task),
		MainWorkspace:  task.IsMain(),
		Lead:           orchestrator.leadOf(task),
		SSHConnections: orchestrator.sshConnectionNames(),
		// A folder outside git, such as the home of a bot, holds no application.
		RunsApplication: task.Branch != "",
		Workflow:        orchestrator.workflowStanding(task),
	})
}

// writeGeneratedFiles writes the files a provider needs, such as an OpenCode
// plugin, and keeps them out of git.
func (orchestrator *Orchestrator) writeGeneratedFiles(task domain.Task, project domain.Project, files []GeneratedFile) error {
	if project.GitRepository {
		_ = orchestrator.dependencies.Worktrees.ExcludeFromGit(context.Background(), project.Path, orchestrator.dependencies.Contexts.ContextDirectory()+"/")
	}
	for _, file := range files {
		relative, err := filepath.Rel(task.WorktreePath, file.Path)
		if err != nil {
			return err
		}
		if err := gitcommand.WriteInside(task.WorktreePath, relative, file.Content, generatedFileMode); err != nil {
			return fmt.Errorf("writing a file for the agent: %w", err)
		}
		if project.GitRepository {
			_ = orchestrator.dependencies.Worktrees.ExcludeFromGit(context.Background(), project.Path, filepath.ToSlash(relative))
		}
	}
	return nil
}

// discoverSession asks the provider for the session it started until found,
// the agent ends or the timeout passes.
func (orchestrator *Orchestrator) discoverSession(task domain.Task, session domain.AgentSession) {
	startedAfter := session.StartedAt.Add(-discoveryClockMargin)
	deadline := session.StartedAt.Add(discoveryTimeout)

	for time.Now().Before(deadline) {
		interval := discoverySlowInterval
		if time.Since(session.StartedAt) < discoveryFastDuration {
			interval = discoveryFastInterval
		}
		time.Sleep(interval)

		if !orchestrator.isRunningSession(session.TerminalID, session.ID) {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), discoverySlowInterval)
		identifier, err := orchestrator.dependencies.Agents.DiscoverSession(ctx, session.ProviderIdentifier, task.WorktreePath, startedAfter)
		cancel()
		if err == nil && identifier != "" {
			_ = orchestrator.dependencies.Sessions.SetProviderSessionIdentifier(session.ID, identifier)
			orchestrator.publishSession(task.ID)
			return
		}
	}
}

// RecordProviderSession stores the session identifier an agent reported
// through its hooks, for instance after Claude Code starts a new
// conversation with /clear.
func (orchestrator *Orchestrator) RecordProviderSession(taskID string, agentID string, identifier string) {
	if identifier == "" {
		return
	}
	if agentID == "" {
		agentID = domain.AgentTerminalID(taskID)
	}
	orchestrator.mutex.Lock()
	sessionID := orchestrator.runningAgents[agentID].sessionID
	orchestrator.mutex.Unlock()
	if sessionID == "" {
		return
	}
	_ = orchestrator.dependencies.Sessions.SetProviderSessionIdentifier(sessionID, identifier)
	orchestrator.publishSession(taskID)
}

// ObserveOutput notes when each terminal of a task last printed something,
// which tells a silent agent from a working one.
func (orchestrator *Orchestrator) ObserveOutput(terminalID string, taskID string, _ []byte) {
	if taskID == "" {
		return
	}
	orchestrator.outputMutex.Lock()
	orchestrator.lastOutput[terminalID] = time.Now()
	orchestrator.outputMutex.Unlock()
}

// ObserveExit ends the session when an agent terminal of a task exits.
func (orchestrator *Orchestrator) ObserveExit(terminalID string, taskID string, exitCode int) {
	orchestrator.outputMutex.Lock()
	delete(orchestrator.lastOutput, terminalID)
	orchestrator.outputMutex.Unlock()
	if !domain.IsAgentTerminal(taskID, terminalID) {
		// The watch of the shells no longer sees one that closed: the agent
		// typed in it ends here, or its last status would stay.
		if orchestrator.IsDetectedAgent(terminalID) {
			orchestrator.SetDetectedAgent(taskID, terminalID, "")
		}
		return
	}
	orchestrator.mutex.Lock()
	sessionID := orchestrator.runningAgents[terminalID].sessionID
	delete(orchestrator.runningAgents, terminalID)
	orchestrator.mutex.Unlock()
	orchestrator.noteRunningAgents()

	stopped := exitCode == stoppedExitCode
	if sessionID != "" {
		if stopped {
			_ = orchestrator.dependencies.Sessions.Interrupt(sessionID, time.Now())
		} else {
			_ = orchestrator.dependencies.Sessions.End(sessionID, time.Now(), exitCode)
		}
		orchestrator.publishSession(taskID)
	}
	if exitCode == 0 || stopped {
		orchestrator.SetAgentStatus(taskID, terminalID, domain.TaskStatusIdle)
	} else {
		orchestrator.SetAgentStatus(taskID, terminalID, domain.TaskStatusFailed)
	}
}

// InterruptRunningSessions records the end of the sessions still running,
// before the application stops their terminals and quits without waiting for
// them to exit.
func (orchestrator *Orchestrator) InterruptRunningSessions() {
	orchestrator.mutex.Lock()
	sessionIDs := make([]string, 0, len(orchestrator.runningAgents))
	for _, agent := range orchestrator.runningAgents {
		sessionIDs = append(sessionIDs, agent.sessionID)
	}
	orchestrator.mutex.Unlock()
	now := time.Now()
	for _, sessionID := range sessionIDs {
		_ = orchestrator.dependencies.Sessions.Interrupt(sessionID, now)
	}
}

func (orchestrator *Orchestrator) isRunningSession(terminalID string, sessionID string) bool {
	orchestrator.mutex.Lock()
	defer orchestrator.mutex.Unlock()
	return orchestrator.runningAgents[terminalID].sessionID == sessionID
}

// RunningSession returns the session of the agent this application runs in a
// terminal, empty when none runs there.
func (orchestrator *Orchestrator) RunningSession(terminalID string) string {
	orchestrator.mutex.Lock()
	defer orchestrator.mutex.Unlock()
	return orchestrator.runningAgents[terminalID].sessionID
}

// RunningAgents returns the terminals whose agent runs, with their task.
func (orchestrator *Orchestrator) RunningAgents() map[string]string {
	orchestrator.mutex.Lock()
	defer orchestrator.mutex.Unlock()
	agents := make(map[string]string, len(orchestrator.runningAgents))
	for terminalID, agent := range orchestrator.runningAgents {
		agents[terminalID] = agent.taskID
	}
	return agents
}

func (orchestrator *Orchestrator) runningAgentsOf(taskID string) []string {
	orchestrator.mutex.Lock()
	defer orchestrator.mutex.Unlock()
	terminals := []string{}
	for terminalID := range orchestrator.runningAgents {
		if domain.IsAgentTerminal(taskID, terminalID) {
			terminals = append(terminals, terminalID)
		}
	}
	return terminals
}

func (orchestrator *Orchestrator) publishSession(taskID string) {
	orchestrator.dependencies.Publisher.Publish(domain.EventAgentSessionChanged, domain.AgentSessionChangedEvent{TaskID: taskID})
}

func asFailure(err error, target **failures.Failure) bool {
	return errors.As(err, target)
}

// withEnvironment returns the variables of the first map, then of the second.
func withEnvironment(base map[string]string, added map[string]string) map[string]string {
	if len(added) == 0 {
		return base
	}
	merged := make(map[string]string, len(base)+len(added))
	maps.Copy(merged, base)
	maps.Copy(merged, added)
	return merged
}

// workflowStanding tells the stage of a task with its own worktree. An agent
// starts without it rather than not at all.
func (orchestrator *Orchestrator) workflowStanding(task domain.Task) *domain.WorkflowStanding {
	if orchestrator.dependencies.Workflows == nil || task.IsMain() {
		return nil
	}
	standing, err := orchestrator.dependencies.Workflows.Standing(task.ID)
	if err != nil {
		slog.Warn("reading the stage of a task", "task", task.ID, "error", err)
	}
	return standing
}

func (orchestrator *Orchestrator) sshConnectionNames() []string {
	if orchestrator.dependencies.SSHConnections == nil {
		return nil
	}
	return orchestrator.dependencies.SSHConnections.Names()
}
