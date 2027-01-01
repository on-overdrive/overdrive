package tasks

import (
	"log/slog"

	"github.com/overdrive-app/overdrive/src/domain"
)

// modeOf is the mode chosen for an agent: as asked, or else the one chosen for
// the session it resumes; empty to follow the options of the agent.
func (orchestrator *Orchestrator) modeOf(request AgentStartRequest, terminalID string, providerIdentifier string) string {
	if request.Mode != "" || request.Configured || !request.Resume {
		return request.Mode
	}
	session, err := orchestrator.sessionToResume(request.TaskID, terminalID, request.SessionID)
	if err != nil || session.ProviderIdentifier != providerIdentifier || !session.ModeChosen {
		return ""
	}
	return session.Mode
}

// RecordAgentMode notes the mode an agent reports, which changes without
// Overdrive: with a key in its terminal, or once its plan is approved.
func (orchestrator *Orchestrator) RecordAgentMode(taskID string, agentID string, reported string) {
	if agentID == "" {
		agentID = domain.AgentTerminalID(taskID)
	}
	orchestrator.mutex.Lock()
	agent, running := orchestrator.runningAgents[agentID]
	orchestrator.mutex.Unlock()
	if !running || agent.taskID != taskID {
		return
	}
	mode := orchestrator.dependencies.Agents.ReportedMode(agent.providerIdentifier, reported)
	if mode == "" {
		return
	}
	session, err := orchestrator.dependencies.Sessions.Find(agent.sessionID)
	if err != nil || session.Mode == mode {
		return
	}
	if err := orchestrator.dependencies.Sessions.SetMode(session.ID, mode); err != nil {
		slog.Error("recording the mode of an agent", "error", err)
		return
	}
	orchestrator.publishSession(taskID)
}
