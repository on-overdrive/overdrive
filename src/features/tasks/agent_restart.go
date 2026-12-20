package tasks

import (
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// forgottenRunPollInterval is how often a restart checks that the run it
// stopped is recorded as ended.
const forgottenRunPollInterval = 20 * time.Millisecond

// RestartAgent stops the agent of a terminal, then resumes its session with
// what the request changes, such as its sandbox or its mode. An agent that does not run
// is resumed.
func (orchestrator *Orchestrator) RestartAgent(request AgentStartRequest) error {
	if request.TerminalID == "" {
		request.TerminalID = domain.AgentTerminalID(request.TaskID)
	}
	if !domain.IsAgentTerminal(request.TaskID, request.TerminalID) {
		return failures.New(failures.KindInvalidInput, "an agent runs in an agent terminal of its task")
	}
	if orchestrator.dependencies.Terminals.IsRunning(request.TerminalID) {
		if err := orchestrator.stopAndWait(request.TerminalID); err != nil {
			return err
		}
		if err := orchestrator.waitUntilForgotten(request.TerminalID); err != nil {
			return err
		}
	}
	request.Resume = true
	return orchestrator.StartAgent(request)
}

// waitUntilForgotten waits for the exit of the agent of a terminal to be
// recorded: the terminal reports the exit before its observers hear of it,
// and a late exit would end the session resumed meanwhile.
func (orchestrator *Orchestrator) waitUntilForgotten(terminalID string) error {
	deadline := time.Now().Add(transferStopTimeout)
	for orchestrator.RunningSession(terminalID) != "" {
		if time.Now().After(deadline) {
			return failures.New(failures.KindConflict, "the previous agent did not stop")
		}
		time.Sleep(forgottenRunPollInterval)
	}
	return nil
}
