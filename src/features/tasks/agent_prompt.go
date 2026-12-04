package tasks

import (
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// agentQuietPeriod is how long an agent waits at its prompt before it is
// told something: a shorter pause may be the user about to type.
const agentQuietPeriod = time.Minute

// submitDelay lets the agent take in the pasted text before it is sent.
const submitDelay = 200 * time.Millisecond

// Bracketed paste markers: the agent reads the text between them as pasted,
// lines and all, instead of sending it at the first line break.
const (
	pasteStart = "\x1b[200~"
	pasteEnd   = "\x1b[201~"
)

// AgentBusy tells that an agent of the task works, waits for an answer, or
// only just stopped, so nothing should change under it.
func (orchestrator *Orchestrator) AgentBusy(taskID string) bool {
	orchestrator.mutex.Lock()
	defer orchestrator.mutex.Unlock()
	now := time.Now()
	for agentID, status := range orchestrator.agentStatuses[taskID] {
		switch status {
		case domain.TaskStatusRunning, domain.TaskStatusWaitingForInput, domain.TaskStatusCreating:
			return true
		}
		if since, known := orchestrator.agentStatusSince[taskID][agentID]; known && now.Sub(since) < agentQuietPeriod && orchestrator.dependencies.Terminals.IsRunning(agentID) {
			return true
		}
	}
	return false
}

// SendPrompt types an instruction at the prompt of the first agent of a
// task, as the user would. It reports false, without an error, when the
// instruction should be sent again later: the agent is busy, or it did not
// run and its last session was resumed.
func (orchestrator *Orchestrator) SendPrompt(taskID string, prompt string) (bool, error) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return false, failures.New(failures.KindInvalidInput, "the instruction is empty")
	}
	task, err := orchestrator.dependencies.Repository.Find(taskID)
	if err != nil {
		return false, err
	}
	if task.WorktreePath == "" {
		return false, failures.New(failures.KindConflict, "the worktree of the task is not ready")
	}
	if orchestrator.AgentBusy(taskID) {
		return false, nil
	}
	terminalID := domain.AgentTerminalID(taskID)
	if !orchestrator.dependencies.Terminals.IsRunning(terminalID) {
		// Typed once the resumed agent has settled at its prompt, which works
		// for every agent, unlike a prompt given on the command line.
		return false, orchestrator.StartAgent(AgentStartRequest{TaskID: taskID, TerminalID: terminalID, Resume: true})
	}
	// The agent hears of the instruction through its hooks once it starts
	// on it; until then the caller waits before telling it more.
	text := strings.ReplaceAll(prompt, "\r\n", "\n")
	if err := orchestrator.dependencies.Terminals.Write(terminalID, pasteStart+text+pasteEnd); err != nil {
		return false, err
	}
	time.Sleep(submitDelay)
	if err := orchestrator.dependencies.Terminals.Write(terminalID, "\r"); err != nil {
		return false, err
	}
	return true, nil
}
