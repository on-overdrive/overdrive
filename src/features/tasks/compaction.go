package tasks

import (
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

const (
	// compactCommand asks an agent to sum its conversation up; Claude Code,
	// Codex, OpenCode and pi all know it.
	compactCommand = "/compact"
	// compactionSettleDelay lets the agent write the tokens of its last
	// request before they are read.
	compactionSettleDelay = 2 * time.Second
	// compactionInterval keeps an agent from being asked to compact again
	// while the previous compaction may still run.
	compactionInterval = 2 * time.Minute
)

// compactIfFull asks an agent that ended its turn to compact its
// conversation once its context passes the share the user chose. Only the
// agents that cannot be told that share at launch are asked, and only when
// their records tell the size of the context of their model.
func (orchestrator *Orchestrator) compactIfFull(taskID string, terminalID string) {
	percentage := orchestrator.TokenSavings().AutoCompactPercentage
	if percentage <= 0 {
		return
	}
	time.Sleep(compactionSettleDelay)
	orchestrator.mutex.Lock()
	agent, running := orchestrator.runningAgents[terminalID]
	status := orchestrator.agentStatuses[taskID][terminalID]
	lastCompaction := orchestrator.lastCompaction[terminalID]
	orchestrator.mutex.Unlock()
	// The user may have sent something meanwhile.
	if !running || status != domain.TaskStatusCompleted || time.Since(lastCompaction) < compactionInterval {
		return
	}
	session, err := orchestrator.dependencies.Sessions.Find(agent.sessionID)
	if err != nil {
		return
	}
	state, found := orchestrator.conversationState(session)
	if !found || !needsCompaction(state, percentage) {
		return
	}
	orchestrator.mutex.Lock()
	orchestrator.lastCompaction[terminalID] = time.Now()
	orchestrator.mutex.Unlock()
	if orchestrator.dependencies.Terminals.Write(terminalID, compactCommand) != nil {
		return
	}
	time.Sleep(submitDelay)
	_ = orchestrator.dependencies.Terminals.Write(terminalID, "\r")
}

// needsCompaction tells whether the context passed the chosen share of the
// window of the model; an unknown window never does.
func needsCompaction(state ConversationState, percentage int) bool {
	return state.ContextWindow > 0 && state.ContextTokens*maximumPercentage >= state.ContextWindow*percentage
}
