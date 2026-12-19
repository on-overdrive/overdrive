package tasks

import (
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// exitObservedTimeout bounds the wait for a stopped agent to have its end
// recorded, before its conversation starts again.
const exitObservedTimeout = 5 * time.Second

// continuePrompt is given to an agent restarted on another model in the
// middle of its work.
const continuePrompt = "You were restarted on another model. Go on with your work where you left it."

// ModelChange is the model and effort an agent goes on with; empty keeps
// those of the settings.
type ModelChange struct {
	TaskID     string `json:"taskId"`
	TerminalID string `json:"terminalId"`
	Model      string `json:"model"`
	Effort     string `json:"effort"`
}

// ChangeModel has the conversation of an agent go on with another model. A
// running agent restarts at once, resuming its conversation, and goes on with
// its work when it was working; a stopped one takes the model when it starts
// again.
func (orchestrator *Orchestrator) ChangeModel(change ModelChange) error {
	terminalID := change.TerminalID
	if terminalID == "" {
		terminalID = domain.AgentTerminalID(change.TaskID)
	}
	if !domain.IsAgentTerminal(change.TaskID, terminalID) {
		return failures.New(failures.KindInvalidInput, "a model is chosen for an agent terminal of its task")
	}
	session, err := orchestrator.dependencies.Sessions.LatestForAgent(change.TaskID, terminalID)
	if err != nil || session.ID == "" {
		return failures.New(failures.KindNotFound, "this agent has no conversation yet")
	}
	choice := domain.ModelChoice{Model: strings.TrimSpace(change.Model), Effort: strings.TrimSpace(change.Effort)}
	if err := orchestrator.dependencies.Sessions.SetChoice(session.ID, choice); err != nil {
		return err
	}
	orchestrator.publishSession(change.TaskID)
	if !orchestrator.dependencies.Terminals.IsRunning(terminalID) {
		return nil
	}
	prompt := ""
	switch orchestrator.AgentStatuses(change.TaskID)[terminalID] {
	case domain.TaskStatusRunning, domain.TaskStatusCreating:
		prompt = continuePrompt
	}
	if err := orchestrator.stopAndWait(terminalID); err != nil {
		return err
	}
	orchestrator.waitForExitObserved(terminalID)
	return orchestrator.StartAgent(AgentStartRequest{
		TaskID:             change.TaskID,
		TerminalID:         terminalID,
		ProviderIdentifier: session.ProviderIdentifier,
		Resume:             true,
		SessionID:          session.ID,
		Prompt:             prompt,
	})
}

// waitForExitObserved waits until the end of a stopped agent is recorded, so
// that it does not close the conversation resumed after it.
func (orchestrator *Orchestrator) waitForExitObserved(terminalID string) {
	deadline := time.Now().Add(exitObservedTimeout)
	for time.Now().Before(deadline) {
		orchestrator.mutex.Lock()
		_, running := orchestrator.runningAgents[terminalID]
		orchestrator.mutex.Unlock()
		if !running {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
}
