package tasks

import (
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
	// TerminalID is the agent terminal the new agent runs in.
	TerminalID         string `json:"terminalId"`
	ProviderIdentifier string `json:"providerIdentifier"`
	// Notes tell the new agent what is left to do.
	Notes string `json:"notes"`
}

// Transfer starts another agent on the work of a session. The agent of that
// session stops first, so two agents never change the same files; its session
// can still be resumed.
func (orchestrator *Orchestrator) Transfer(request TransferRequest) error {
	session, err := orchestrator.sessionToResume(request.TaskID, "", request.SessionID)
	if err != nil {
		return err
	}
	launcher := orchestrator.dependencies.Agents
	if !launcher.SupportsPrompt(request.ProviderIdentifier) {
		return failures.New(failures.KindInvalidInput, "this agent cannot be given a first instruction")
	}
	terminals := orchestrator.dependencies.Terminals
	if !domain.IsAgentTerminal(request.TaskID, request.TerminalID) || terminals.IsRunning(request.TerminalID) {
		return failures.New(failures.KindInvalidInput, "the new agent needs a free agent terminal of its task")
	}
	task, err := orchestrator.dependencies.Repository.Find(request.TaskID)
	if err != nil {
		return err
	}
	if task.WorktreePath == "" {
		return failures.New(failures.KindConflict, "the worktree of the task is not ready")
	}

	path, err := orchestrator.dependencies.Contexts.WriteHandoff(task.WorktreePath, HandoffRendering{
		TaskTitle:     task.Title,
		PreviousAgent: session.ProviderIdentifier,
		Transcript:    launcher.Transcript(session.ProviderIdentifier, session.ProviderSessionIdentifier),
		Notes:         request.Notes,
	})
	if err != nil {
		return err
	}
	if orchestrator.isRunningSession(session.TerminalID, session.ID) {
		if err := orchestrator.stopAndWait(session.TerminalID); err != nil {
			return err
		}
	}
	return orchestrator.StartAgent(AgentStartRequest{
		TaskID:             request.TaskID,
		TerminalID:         request.TerminalID,
		ProviderIdentifier: request.ProviderIdentifier,
		Prompt:             "Take over this task from another agent: read " + path + " first.",
	})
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
