package tasks

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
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

// AgentStartRequest names the agent to run: its task, its terminal (and
// pane), and its provider, empty for the agent of the task.
type AgentStartRequest struct {
	TaskID             string `json:"taskId"`
	TerminalID         string `json:"terminalId"`
	ProviderIdentifier string `json:"providerIdentifier"`
	// Resume continues the last session of this agent when it can.
	Resume bool `json:"resume"`
}

// runningAgent is an agent whose process runs.
type runningAgent struct {
	taskID             string
	sessionID          string
	providerIdentifier string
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

	contextFile, err := orchestrator.writeContext(task, project)
	if err != nil {
		return err
	}
	specification := AgentSpecification{
		TaskID:           task.ID,
		WorkingDirectory: task.WorktreePath,
		ContextFile:      contextFile,
		HookExecutable:   orchestrator.dependencies.HookExecutable,
	}

	command, err := orchestrator.agentCommand(task.ID, terminalID, providerIdentifier, specification, request.Resume)
	if err != nil {
		return err
	}
	if err := orchestrator.writeGeneratedFiles(task, project, command.Files); err != nil {
		return err
	}

	session := domain.AgentSession{
		ID:                        domain.NewIdentifier(),
		TaskID:                    task.ID,
		TerminalID:                terminalID,
		ProviderIdentifier:        providerIdentifier,
		ProviderSessionIdentifier: command.SessionIdentifier,
		StartedAt:                 time.Now(),
	}
	if err := orchestrator.dependencies.Sessions.Start(session); err != nil {
		return err
	}

	err = orchestrator.dependencies.Terminals.Start(TerminalStart{
		TerminalID:       terminalID,
		TaskID:           task.ID,
		Role:             domain.TerminalRoleAgent,
		Title:            task.Title,
		Command:          command.Arguments,
		WorkingDirectory: task.WorktreePath,
		Environment:      orchestrator.dependencies.Hooks.Environment(task.ID, terminalID),
	})
	if err != nil {
		_ = orchestrator.dependencies.Sessions.End(session.ID, time.Now(), -1)
		return failures.Wrap(failures.KindExecutableMissing, "could not start the agent", err)
	}

	orchestrator.mutex.Lock()
	orchestrator.runningAgents[terminalID] = runningAgent{taskID: task.ID, sessionID: session.ID, providerIdentifier: providerIdentifier}
	orchestrator.mutex.Unlock()
	orchestrator.SetAgentStatus(task.ID, terminalID, domain.TaskStatusIdle)
	orchestrator.publishSession(task.ID)

	if session.ProviderSessionIdentifier == "" {
		go orchestrator.discoverSession(task, session)
	}
	return nil
}

func (orchestrator *Orchestrator) agentCommand(taskID string, terminalID string, providerIdentifier string, specification AgentSpecification, resume bool) (AgentCommand, error) {
	launcher := orchestrator.dependencies.Agents
	if resume && launcher.SupportsResume(providerIdentifier) {
		latest, err := orchestrator.dependencies.Sessions.LatestForAgent(taskID, terminalID)
		if err == nil && latest.ProviderIdentifier == providerIdentifier {
			return launcher.Resume(providerIdentifier, specification, latest.ProviderSessionIdentifier)
		}
	}
	return launcher.Launch(providerIdentifier, specification)
}

func (orchestrator *Orchestrator) writeContext(task domain.Task, project domain.Project) (string, error) {
	contexts := orchestrator.dependencies.Contexts
	taskContext, err := contexts.TaskContext(task.ID)
	if err != nil {
		return "", err
	}
	var profile *domain.ContextProfile
	if task.ContextProfileIdentifier != "" {
		profile, _ = contexts.Profile(task.ContextProfileIdentifier)
	}
	return contexts.WriteContext(task.WorktreePath, ContextRendering{
		TaskTitle:   task.Title,
		Branch:      task.Branch,
		BaseBranch:  project.BaseBranch,
		Profile:     profile,
		TaskContext: taskContext,
	})
}

// writeGeneratedFiles writes the files a provider needs, such as an OpenCode
// plugin, and keeps them out of git.
func (orchestrator *Orchestrator) writeGeneratedFiles(task domain.Task, project domain.Project, files []GeneratedFile) error {
	if project.GitRepository {
		_ = orchestrator.dependencies.Worktrees.ExcludeFromGit(context.Background(), project.Path, orchestrator.dependencies.Contexts.ContextDirectory()+"/")
	}
	for _, file := range files {
		if err := os.MkdirAll(filepath.Dir(file.Path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(file.Path, []byte(file.Content), 0o644); err != nil {
			return err
		}
		if relative, err := filepath.Rel(task.WorktreePath, file.Path); err == nil && project.GitRepository {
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

// ObserveOutput is part of the terminal observer contract; the orchestrator
// only cares about exits.
func (orchestrator *Orchestrator) ObserveOutput(string, string, []byte) {}

// ObserveExit ends the session when an agent terminal of a task exits.
func (orchestrator *Orchestrator) ObserveExit(terminalID string, taskID string, exitCode int) {
	if !domain.IsAgentTerminal(taskID, terminalID) {
		return
	}
	orchestrator.mutex.Lock()
	sessionID := orchestrator.runningAgents[terminalID].sessionID
	delete(orchestrator.runningAgents, terminalID)
	orchestrator.mutex.Unlock()

	if sessionID != "" {
		_ = orchestrator.dependencies.Sessions.End(sessionID, time.Now(), exitCode)
		orchestrator.publishSession(taskID)
	}
	if exitCode == 0 {
		orchestrator.SetAgentStatus(taskID, terminalID, domain.TaskStatusIdle)
	} else {
		orchestrator.SetAgentStatus(taskID, terminalID, domain.TaskStatusFailed)
	}
}

func (orchestrator *Orchestrator) isRunningSession(terminalID string, sessionID string) bool {
	orchestrator.mutex.Lock()
	defer orchestrator.mutex.Unlock()
	return orchestrator.runningAgents[terminalID].sessionID == sessionID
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
