package tasks

import (
	"encoding/json"
	"log/slog"
	"sort"
)

// Setting keys of the automatic resume.
const (
	autoResumeSettingKey     = "agents.autoResume"
	agentsAtShutdownSettings = "agents.runningAtShutdown"
)

// rememberedAgent is an agent that ran when the application stopped.
type rememberedAgent struct {
	TaskID             string `json:"taskId"`
	TerminalID         string `json:"terminalId"`
	ProviderIdentifier string `json:"providerIdentifier"`
}

// AutoResume reports whether the agents running when the application quits
// are resumed on the next launch. It is off by default.
func (orchestrator *Orchestrator) AutoResume() bool {
	value, found, err := orchestrator.dependencies.Settings.Get(autoResumeSettingKey)
	return err == nil && found && value == "true"
}

// SetAutoResume turns the automatic resume on or off.
func (orchestrator *Orchestrator) SetAutoResume(enabled bool) error {
	value := "false"
	if enabled {
		value = "true"
	}
	return orchestrator.dependencies.Settings.Set(autoResumeSettingKey, value)
}

// RememberRunningAgents notes the agents still running, before the
// application stops their terminals. The list is then kept as it is, so the
// exits that stopping causes do not empty it.
func (orchestrator *Orchestrator) RememberRunningAgents() error {
	orchestrator.rememberMutex.Lock()
	defer orchestrator.rememberMutex.Unlock()
	orchestrator.quitting = true
	return orchestrator.saveRunningAgents()
}

// noteRunningAgents keeps the list up to date as agents start and end: an
// application that is killed or crashes notes nothing on its way out.
func (orchestrator *Orchestrator) noteRunningAgents() {
	orchestrator.rememberMutex.Lock()
	defer orchestrator.rememberMutex.Unlock()
	if orchestrator.quitting {
		return
	}
	if err := orchestrator.saveRunningAgents(); err != nil {
		slog.Error("noting the running agents", "error", err)
	}
}

// saveRunningAgents stores the running agents; rememberMutex is held, so an
// older list never replaces a newer one.
func (orchestrator *Orchestrator) saveRunningAgents() error {
	orchestrator.mutex.Lock()
	agents := make([]rememberedAgent, 0, len(orchestrator.runningAgents))
	for terminalID, agent := range orchestrator.runningAgents {
		agents = append(agents, rememberedAgent{TaskID: agent.taskID, TerminalID: terminalID, ProviderIdentifier: agent.providerIdentifier})
	}
	orchestrator.mutex.Unlock()

	sort.Slice(agents, func(first int, second int) bool { return agents[first].TerminalID < agents[second].TerminalID })
	encoded, err := json.Marshal(agents)
	if err != nil {
		return err
	}
	return orchestrator.dependencies.Settings.Set(agentsAtShutdownSettings, string(encoded))
}

// ResumeRememberedAgents resumes, when the option is on, the agents that ran
// when the application stopped, each in its own terminal. It runs once, at
// launch, and clears the list either way; the resumed agents are noted again.
func (orchestrator *Orchestrator) ResumeRememberedAgents() {
	// Agents taken over from the previous application are running already.
	defer orchestrator.noteRunningAgents()
	value, found, err := orchestrator.dependencies.Settings.Get(agentsAtShutdownSettings)
	if err != nil || !found || value == "" {
		return
	}
	_ = orchestrator.dependencies.Settings.Set(agentsAtShutdownSettings, "")
	if !orchestrator.AutoResume() {
		return
	}
	var agents []rememberedAgent
	if json.Unmarshal([]byte(value), &agents) != nil {
		return
	}
	for _, agent := range agents {
		if _, err := orchestrator.dependencies.Repository.Find(agent.TaskID); err != nil {
			continue
		}
		_ = orchestrator.StartAgent(AgentStartRequest{
			TaskID:             agent.TaskID,
			TerminalID:         agent.TerminalID,
			ProviderIdentifier: agent.ProviderIdentifier,
			Resume:             true,
		})
	}
}
