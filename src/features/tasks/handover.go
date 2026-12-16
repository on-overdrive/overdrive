package tasks

import (
	"encoding/json"
	"maps"

	"github.com/overdrive-app/overdrive/src/domain"
)

// Handover is what the orchestrator knows about the agents left running while
// the application restarts.
type Handover struct {
	Agents []HandedAgent `json:"agents"`
	// Statuses holds the status of each agent of each task.
	Statuses map[string]map[string]domain.TaskStatus `json:"statuses"`
	// Detected maps a shell to the agent the user started in it.
	Detected map[string]string `json:"detected"`
}

// HandedAgent is an agent whose process keeps running.
type HandedAgent struct {
	TerminalID         string `json:"terminalId"`
	TaskID             string `json:"taskId"`
	SessionID          string `json:"sessionId"`
	ProviderIdentifier string `json:"providerIdentifier"`
	Unattended         bool   `json:"unattended,omitempty"`
}

// HandOver returns what the next application needs to follow the agents.
func (orchestrator *Orchestrator) HandOver() Handover {
	orchestrator.mutex.Lock()
	defer orchestrator.mutex.Unlock()
	handover := Handover{
		Agents:   []HandedAgent{},
		Statuses: map[string]map[string]domain.TaskStatus{},
		Detected: maps.Clone(orchestrator.detectedAgents),
	}
	for terminalID, agent := range orchestrator.runningAgents {
		handover.Agents = append(handover.Agents, HandedAgent{
			TerminalID: terminalID, TaskID: agent.taskID, SessionID: agent.sessionID, ProviderIdentifier: agent.providerIdentifier,
			Unattended: agent.unattended,
		})
	}
	for taskID, statuses := range orchestrator.agentStatuses {
		handover.Statuses[taskID] = maps.Clone(statuses)
	}
	return handover
}

// TakeOver restores what the previous application knew about the terminals
// found again. It comes before RecoverAfterRestart, which then leaves their
// agents alone.
func (orchestrator *Orchestrator) TakeOver(handover Handover, terminals map[string]bool) {
	var unidentified []domain.AgentSession

	orchestrator.mutex.Lock()
	for _, agent := range handover.Agents {
		if !terminals[agent.TerminalID] {
			continue
		}
		orchestrator.runningAgents[agent.TerminalID] = runningAgent{
			taskID: agent.TaskID, sessionID: agent.SessionID, providerIdentifier: agent.ProviderIdentifier,
			unattended: agent.Unattended,
		}
		if session, err := orchestrator.dependencies.Sessions.Find(agent.SessionID); err == nil && session.ProviderSessionIdentifier == "" {
			unidentified = append(unidentified, session)
		}
	}
	for taskID, statuses := range handover.Statuses {
		for terminalID, status := range statuses {
			if !terminals[terminalID] {
				continue
			}
			if orchestrator.agentStatuses[taskID] == nil {
				orchestrator.agentStatuses[taskID] = map[string]domain.TaskStatus{}
			}
			orchestrator.agentStatuses[taskID][terminalID] = status
		}
	}
	for terminalID, providerIdentifier := range handover.Detected {
		if terminals[terminalID] {
			orchestrator.detectedAgents[terminalID] = providerIdentifier
		}
	}
	orchestrator.mutex.Unlock()

	orchestrator.forgetRemembered(terminals)
	for _, session := range unidentified {
		if task, err := orchestrator.dependencies.Repository.Find(session.TaskID); err == nil {
			go orchestrator.discoverSession(task, session)
		}
	}
}

// forgetRemembered takes the agents still running off the list of those to
// resume: one that ended while the application restarted stays ended.
func (orchestrator *Orchestrator) forgetRemembered(terminals map[string]bool) {
	value, found, err := orchestrator.dependencies.Settings.Get(agentsAtShutdownSettings)
	var agents []rememberedAgent
	if err != nil || !found || json.Unmarshal([]byte(value), &agents) != nil {
		return
	}
	remaining := []rememberedAgent{}
	for _, agent := range agents {
		if !terminals[agent.TerminalID] {
			remaining = append(remaining, agent)
		}
	}
	if encoded, err := json.Marshal(remaining); err == nil {
		_ = orchestrator.dependencies.Settings.Set(agentsAtShutdownSettings, string(encoded))
	}
}
