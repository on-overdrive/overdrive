package tasks

import (
	"context"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

const (
	// silentAgentDelay is how long an agent said to work may print nothing
	// before it is taken as idle: a working agent keeps redrawing its
	// spinner and elapsed time, so a long silence means a turn whose end
	// was never reported, such as a compaction while idle.
	silentAgentDelay = time.Minute
	// silentAgentInterval is how often the agents said to work are looked at.
	silentAgentInterval = 15 * time.Second
)

// WatchSilentAgents settles the agents said to work that went silent, until
// the context ends. Agents without hooks are left to the activity detector.
func (orchestrator *Orchestrator) WatchSilentAgents(ctx context.Context) {
	ticker := time.NewTicker(silentAgentInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			orchestrator.settleSilentAgents(time.Now())
		}
	}
}

// settleSilentAgents turns back to idle the agents with hooks said to work
// that printed nothing since they were, for longer than the delay, and those
// whose terminal is gone, which nothing else would settle.
func (orchestrator *Orchestrator) settleSilentAgents(now time.Time) {
	type agentOfTask struct{ taskID, agentID string }
	var silent []agentOfTask

	orchestrator.outputMutex.Lock()
	lastOutput := make(map[string]time.Time, len(orchestrator.lastOutput))
	for terminalID, at := range orchestrator.lastOutput {
		lastOutput[terminalID] = at
	}
	orchestrator.outputMutex.Unlock()

	orchestrator.mutex.Lock()
	for taskID, statuses := range orchestrator.agentStatuses {
		for agentID, status := range statuses {
			if status != domain.TaskStatusRunning {
				continue
			}
			// A status carried over a restart has no time: the output since
			// tells whether the agent still works.
			lastSign := orchestrator.agentStatusSince[taskID][agentID]
			if output := lastOutput[agentID]; output.After(lastSign) {
				lastSign = output
			}
			if now.Sub(lastSign) >= silentAgentDelay {
				silent = append(silent, agentOfTask{taskID, agentID})
			}
		}
	}
	orchestrator.mutex.Unlock()

	for _, agent := range silent {
		if !orchestrator.dependencies.Terminals.IsRunning(agent.agentID) || orchestrator.AgentUsesHooks(agent.taskID, agent.agentID) {
			orchestrator.SetAgentStatus(agent.taskID, agent.agentID, domain.TaskStatusIdle)
		}
	}
}
