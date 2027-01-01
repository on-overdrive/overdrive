package tasks

import (
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

// SetAgentStatus records the status of one agent of a task, announces it,
// and gives the task the most urgent status of its agents.
func (orchestrator *Orchestrator) SetAgentStatus(taskID string, agentID string, status domain.TaskStatus) {
	if !status.Valid() {
		return
	}
	if agentID == "" {
		agentID = domain.AgentTerminalID(taskID)
	}
	orchestrator.mutex.Lock()
	statuses, exists := orchestrator.agentStatuses[taskID]
	if !exists {
		statuses = map[string]domain.TaskStatus{}
		orchestrator.agentStatuses[taskID] = statuses
	}
	changed := statuses[agentID] != status
	statuses[agentID] = status
	if changed {
		if orchestrator.agentStatusSince[taskID] == nil {
			orchestrator.agentStatusSince[taskID] = map[string]time.Time{}
		}
		orchestrator.agentStatusSince[taskID][agentID] = time.Now()
	}
	if agent, running := orchestrator.runningAgents[agentID]; running && (status == domain.TaskStatusCompleted || status == domain.TaskStatusFailed) {
		agent.unattended = false
		orchestrator.runningAgents[agentID] = agent
	}
	summary := domain.MostUrgent(valuesOf(statuses))
	orchestrator.mutex.Unlock()

	if changed {
		orchestrator.dependencies.Publisher.Publish(domain.EventAgentStatusChanged, domain.AgentStatusChangedEvent{
			TaskID: taskID, TerminalID: agentID, Status: status,
		})
	}
	orchestrator.SetStatus(taskID, summary)
	if changed && status == domain.TaskStatusCompleted {
		go orchestrator.compactIfFull(taskID, agentID)
	}
}

// ClearFinished turns the finished turns and the failed agents of a task the
// user looked at back to idle. It reports whether an agent was cleared.
func (orchestrator *Orchestrator) ClearFinished(taskID string) bool {
	orchestrator.mutex.Lock()
	var finished []string
	for agentID, status := range orchestrator.agentStatuses[taskID] {
		if status == domain.TaskStatusCompleted || status == domain.TaskStatusFailed {
			finished = append(finished, agentID)
		}
	}
	orchestrator.mutex.Unlock()
	for _, agentID := range finished {
		orchestrator.SetAgentStatus(taskID, agentID, domain.TaskStatusIdle)
	}
	return len(finished) > 0
}

// AgentStatuses returns the status of each agent of a task.
func (orchestrator *Orchestrator) AgentStatuses(taskID string) map[string]domain.TaskStatus {
	orchestrator.mutex.Lock()
	defer orchestrator.mutex.Unlock()
	statuses := map[string]domain.TaskStatus{}
	for agentID, status := range orchestrator.agentStatuses[taskID] {
		statuses[agentID] = status
	}
	return statuses
}

// AgentStatusSince tells when an agent took its status, zero when it has none.
func (orchestrator *Orchestrator) AgentStatusSince(taskID string, agentID string) time.Time {
	orchestrator.mutex.Lock()
	defer orchestrator.mutex.Unlock()
	return orchestrator.agentStatusSince[taskID][agentID]
}

// AgentStatusSince is the one of the orchestrator, as a package function so it
// does not cross the Wails bridge.
func AgentStatusSince(service *Service, taskID string, agentID string) time.Time {
	return service.orchestrator.AgentStatusSince(taskID, agentID)
}

func valuesOf(statuses map[string]domain.TaskStatus) []domain.TaskStatus {
	values := make([]domain.TaskStatus, 0, len(statuses))
	for _, status := range statuses {
		values = append(values, status)
	}
	return values
}

// SetDetectedAgent records the agent the user started by hand in a shell of
// a task, or its end when provider is empty. The shell then counts as an
// agent of the task, followed through its output.
func (orchestrator *Orchestrator) SetDetectedAgent(taskID string, terminalID string, providerIdentifier string) {
	orchestrator.mutex.Lock()
	if providerIdentifier == "" {
		delete(orchestrator.detectedAgents, terminalID)
		if statuses, exists := orchestrator.agentStatuses[taskID]; exists {
			delete(statuses, terminalID)
		}
		summary := domain.MostUrgent(valuesOf(orchestrator.agentStatuses[taskID]))
		orchestrator.mutex.Unlock()
		orchestrator.dependencies.Publisher.Publish(domain.EventAgentStatusChanged, domain.AgentStatusChangedEvent{
			TaskID: taskID, TerminalID: terminalID, Status: domain.TaskStatusIdle,
		})
		orchestrator.SetStatus(taskID, summary)
		return
	}
	orchestrator.detectedAgents[terminalID] = providerIdentifier
	orchestrator.mutex.Unlock()
	orchestrator.SetAgentStatus(taskID, terminalID, domain.TaskStatusIdle)
}

// IsDetectedAgent reports whether a shell runs an agent the user started.
func (orchestrator *Orchestrator) IsDetectedAgent(terminalID string) bool {
	orchestrator.mutex.Lock()
	defer orchestrator.mutex.Unlock()
	_, detected := orchestrator.detectedAgents[terminalID]
	return detected
}

// WaitingAgents counts the agents that wait for the user, in each task that
// has some.
func (orchestrator *Orchestrator) WaitingAgents() map[string]int {
	orchestrator.mutex.Lock()
	defer orchestrator.mutex.Unlock()
	waiting := map[string]int{}
	for taskID, statuses := range orchestrator.agentStatuses {
		for _, status := range statuses {
			if status == domain.TaskStatusWaitingForInput {
				waiting[taskID]++
			}
		}
	}
	return waiting
}

// forgetStatuses drops the statuses of the agents of a deleted task.
func (orchestrator *Orchestrator) forgetStatuses(taskID string) {
	orchestrator.mutex.Lock()
	defer orchestrator.mutex.Unlock()
	delete(orchestrator.agentStatuses, taskID)
	delete(orchestrator.agentStatusSince, taskID)
}

// WorkingAgents counts the agents of every task that are being prepared or
// at work; one waiting for the user does not count.
func (orchestrator *Orchestrator) WorkingAgents() int {
	orchestrator.mutex.Lock()
	defer orchestrator.mutex.Unlock()
	working := 0
	for _, statuses := range orchestrator.agentStatuses {
		for _, status := range statuses {
			if status == domain.TaskStatusRunning || status == domain.TaskStatusCreating {
				working++
			}
		}
	}
	return working
}
