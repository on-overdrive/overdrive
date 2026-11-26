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

// Start runs the agent of the task in a new session.
func (orchestrator *Orchestrator) Start(taskID string) error {
	return orchestrator.runAgent(taskID, false)
}

// Resume continues the last session of the agent when it can, otherwise it
// starts a new session.
func (orchestrator *Orchestrator) Resume(taskID string) error {
	return orchestrator.runAgent(taskID, true)
}

// Stop ends the agent of the task.
func (orchestrator *Orchestrator) Stop(taskID string) error {
	return orchestrator.dependencies.Terminals.Close(domain.AgentTerminalID(taskID))
}

func (orchestrator *Orchestrator) runAgent(taskID string, resume bool) error {
	unlock := orchestrator.lockTask(taskID)
	defer unlock()

	terminalID := domain.AgentTerminalID(taskID)
	if orchestrator.dependencies.Terminals.IsRunning(terminalID) {
		return nil
	}
	// A finished agent leaves its terminal behind, with its last output.
	_ = orchestrator.dependencies.Terminals.Close(terminalID)

	task, err := orchestrator.dependencies.Repository.Find(taskID)
	if err != nil {
		return err
	}
	if task.WorktreePath == "" {
		return failures.New(failures.KindConflict, "the worktree of the task is not ready")
	}
	if task.ProviderIdentifier == "" {
		return failures.New(failures.KindInvalidInput, "choose an agent for this workspace")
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

	command, err := orchestrator.agentCommand(task, specification, resume)
	if err != nil {
		return err
	}
	if err := orchestrator.writeGeneratedFiles(task, project, command.Files); err != nil {
		return err
	}

	session := domain.AgentSession{
		ID:                        domain.NewIdentifier(),
		TaskID:                    task.ID,
		ProviderIdentifier:        task.ProviderIdentifier,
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
		Environment:      orchestrator.dependencies.Hooks.Environment(task.ID),
	})
	if err != nil {
		_ = orchestrator.dependencies.Sessions.End(session.ID, time.Now(), -1)
		return failures.Wrap(failures.KindExecutableMissing, "could not start the agent", err)
	}

	orchestrator.mutex.Lock()
	orchestrator.runningSessions[task.ID] = session.ID
	orchestrator.mutex.Unlock()
	orchestrator.publishSession(task.ID)

	if session.ProviderSessionIdentifier == "" {
		go orchestrator.discoverSession(task, session)
	}
	return nil
}

func (orchestrator *Orchestrator) agentCommand(task domain.Task, specification AgentSpecification, resume bool) (AgentCommand, error) {
	launcher := orchestrator.dependencies.Agents
	if resume && launcher.SupportsResume(task.ProviderIdentifier) {
		latest, err := orchestrator.dependencies.Sessions.Latest(task.ID)
		if err == nil && latest.ProviderIdentifier == task.ProviderIdentifier {
			return launcher.Resume(task.ProviderIdentifier, specification, latest.ProviderSessionIdentifier)
		}
	}
	return launcher.Launch(task.ProviderIdentifier, specification)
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

		if !orchestrator.isRunningSession(task.ID, session.ID) {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), discoverySlowInterval)
		identifier, err := orchestrator.dependencies.Agents.DiscoverSession(ctx, task.ProviderIdentifier, task.WorktreePath, startedAfter)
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
func (orchestrator *Orchestrator) RecordProviderSession(taskID string, identifier string) {
	if identifier == "" {
		return
	}
	orchestrator.mutex.Lock()
	sessionID := orchestrator.runningSessions[taskID]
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

// ObserveExit ends the session when the agent terminal of a task exits.
func (orchestrator *Orchestrator) ObserveExit(terminalID string, taskID string, exitCode int) {
	if taskID == "" || terminalID != domain.AgentTerminalID(taskID) {
		return
	}
	orchestrator.mutex.Lock()
	sessionID := orchestrator.runningSessions[taskID]
	delete(orchestrator.runningSessions, taskID)
	orchestrator.mutex.Unlock()

	if sessionID != "" {
		_ = orchestrator.dependencies.Sessions.End(sessionID, time.Now(), exitCode)
		orchestrator.publishSession(taskID)
	}
	if exitCode == 0 {
		orchestrator.SetStatus(taskID, domain.TaskStatusIdle)
	} else {
		orchestrator.SetStatus(taskID, domain.TaskStatusFailed)
	}
}

func (orchestrator *Orchestrator) isRunningSession(taskID string, sessionID string) bool {
	orchestrator.mutex.Lock()
	defer orchestrator.mutex.Unlock()
	return orchestrator.runningSessions[taskID] == sessionID
}

func (orchestrator *Orchestrator) publishSession(taskID string) {
	orchestrator.dependencies.Publisher.Publish(domain.EventAgentSessionChanged, domain.AgentSessionChangedEvent{TaskID: taskID})
}

func asFailure(err error, target **failures.Failure) bool {
	return errors.As(err, target)
}
