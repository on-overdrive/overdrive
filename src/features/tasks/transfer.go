package tasks

import (
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// transferStopTimeout bounds the wait for the previous agent to stop.
const transferStopTimeout = 10 * time.Second

// TransferRequest hands the work of a session over to another agent.
type TransferRequest struct {
	TaskID    string `json:"taskId"`
	SessionID string `json:"sessionId"`
	// DestinationTaskID is the task whose worktree the new agent works in,
	// of the same project; empty for the task of the session.
	DestinationTaskID string `json:"destinationTaskId"`
	// TerminalID is the agent terminal the new agent runs in, one of the
	// destination.
	TerminalID         string `json:"terminalId"`
	ProviderIdentifier string `json:"providerIdentifier"`
	// Notes tell the new agent what is left to do.
	Notes string `json:"notes"`
	// Account is the Claude account the new agent runs with, when the user
	// chose one; nil keeps the one of the project. It lets a conversation go
	// on with another subscription.
	Account *string `json:"account,omitempty"`
}

// Transfer starts another agent on the work of a session. The agent of that
// session stops first, so two agents never change the same files; its session
// can still be resumed. In another worktree, the new agent is told where the
// changes of the previous one are: they stay there.
func (orchestrator *Orchestrator) Transfer(request TransferRequest) error {
	session, err := orchestrator.sessionToResume(request.TaskID, "", request.SessionID)
	if err != nil {
		return err
	}
	launcher := orchestrator.dependencies.Agents
	if !launcher.SupportsPrompt(request.ProviderIdentifier) {
		return failures.New(failures.KindInvalidInput, "this agent cannot be given a first instruction")
	}
	destinationID := request.DestinationTaskID
	if destinationID == "" {
		destinationID = request.TaskID
	}
	terminals := orchestrator.dependencies.Terminals
	if !domain.IsAgentTerminal(destinationID, request.TerminalID) || terminals.IsRunning(request.TerminalID) {
		return failures.New(failures.KindInvalidInput, "the new agent needs a free agent terminal of its task")
	}
	task, err := orchestrator.dependencies.Repository.Find(request.TaskID)
	if err != nil {
		return err
	}
	destination, err := orchestrator.transferDestination(task, destinationID)
	if err != nil {
		return err
	}

	rendering := HandoffRendering{
		TaskTitle:     task.Title,
		PreviousAgent: session.ProviderIdentifier,
		Transcript:    launcher.Transcript(session.ProviderIdentifier, session.ProviderSessionIdentifier),
		Notes:         request.Notes,
	}
	if destination.ID != task.ID {
		rendering.PreviousWorktree, rendering.PreviousBranch = task.WorktreePath, task.Branch
	}
	path, err := orchestrator.dependencies.Contexts.WriteHandoff(destination.WorktreePath, rendering)
	if err != nil {
		return err
	}
	if orchestrator.isRunningSession(session.TerminalID, session.ID) {
		if err := orchestrator.stopAndWait(session.TerminalID); err != nil {
			return err
		}
	}
	return orchestrator.StartAgent(AgentStartRequest{
		TaskID:             destination.ID,
		TerminalID:         request.TerminalID,
		ProviderIdentifier: request.ProviderIdentifier,
		Prompt:             "Take over this task from another agent: read " + path + " first.",
		Account:            request.Account,
	})
}

// transferDestination returns the task whose worktree the new agent works in,
// once sure that it can.
func (orchestrator *Orchestrator) transferDestination(source domain.Task, destinationID string) (domain.Task, error) {
	destination := source
	if destinationID != source.ID {
		found, err := orchestrator.dependencies.Repository.Find(destinationID)
		if err != nil {
			return domain.Task{}, err
		}
		if found.ProjectID != source.ProjectID {
			return domain.Task{}, failures.New(failures.KindInvalidInput, "a session can only go to a worktree of the same project")
		}
		destination = found
	}
	if destination.WorktreePath == "" {
		return domain.Task{}, failures.New(failures.KindConflict, "the worktree of the task is not ready")
	}
	missing, err := orchestrator.WorktreeMissing(destination.ID)
	if err != nil {
		return domain.Task{}, err
	}
	if missing {
		return domain.Task{}, failures.New(failures.KindConflict, "the worktree of the task is missing: restore it first")
	}
	return destination, nil
}

// stopAndWait closes a terminal and waits for its process to end.
func (orchestrator *Orchestrator) stopAndWait(terminalID string) error {
	terminals := orchestrator.dependencies.Terminals
	exited, err := terminals.Exited(terminalID)
	if err != nil {
		return err
	}
	if err := terminals.Close(terminalID); err != nil {
		return err
	}
	select {
	case <-exited:
		return nil
	case <-time.After(transferStopTimeout):
		return failures.New(failures.KindConflict, "the previous agent did not stop")
	}
}

// StartPromptedAgent runs a new agent on a first instruction in a free agent
// terminal of a task, in its worktree, as a plugin asks.
func (orchestrator *Orchestrator) StartPromptedAgent(request AgentStartRequest) error {
	if strings.TrimSpace(request.Prompt) == "" {
		return failures.New(failures.KindInvalidInput, "the agent needs a first instruction")
	}
	if !domain.IsAgentTerminal(request.TaskID, request.TerminalID) || orchestrator.dependencies.Terminals.IsRunning(request.TerminalID) {
		return failures.New(failures.KindInvalidInput, "the new agent needs a free agent terminal of its task")
	}
	task, err := orchestrator.dependencies.Repository.Find(request.TaskID)
	if err != nil {
		return err
	}
	if request.ProviderIdentifier == "" {
		request.ProviderIdentifier = task.ProviderIdentifier
	}
	if !orchestrator.dependencies.Agents.SupportsPrompt(request.ProviderIdentifier) {
		return failures.New(failures.KindInvalidInput, "this agent cannot be given a first instruction")
	}
	if _, err := orchestrator.transferDestination(task, task.ID); err != nil {
		return err
	}
	request.Resume, request.SessionID, request.StartFresh = false, "", false
	return orchestrator.StartAgent(request)
}
