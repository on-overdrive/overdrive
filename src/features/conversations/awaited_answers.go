package conversations

import "sort"

// AwaitedAnswer is what an agent waits on the user for, whichever way it asks.
type AwaitedAnswer struct {
	TaskID     string `json:"taskId"`
	TerminalID string `json:"terminalId"`
	// Requests are its questions and permission requests held for an answer.
	Requests []Request `json:"requests"`
	// Menu is the menu it shows in its terminal, if any.
	Menu *TerminalMenu `json:"menu"`
	// AsksForTrust tells that it asks whether to trust its folder.
	AsksForTrust bool `json:"asksForTrust"`
}

// UseRunningAgents gives the source of the agents that may wait on the user.
// It is a package function so it does not cross the Wails bridge.
func UseRunningAgents(service *Service, agents RunningAgentSource) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.agents = agents
}

// WatchTasks tells which tasks the factory shows, none once it closes: their
// agents wait there for the answers of the user.
func (service *Service) WatchTasks(taskIDs []string) {
	service.requests.Watch(taskIDs)
}

// AwaitedAnswers returns what the running agents wait on the user for.
func (service *Service) AwaitedAnswers() ([]AwaitedAnswer, error) {
	awaited := []AwaitedAnswer{}
	service.mutex.Lock()
	agents := service.agents
	service.mutex.Unlock()
	if agents == nil {
		return awaited, nil
	}
	for terminalID, taskID := range agents.RunningAgents() {
		answer := AwaitedAnswer{TaskID: taskID, TerminalID: terminalID, Requests: service.requests.Pending(terminalID)}
		session, found, err := service.sessions.LatestSession(taskID, terminalID)
		if err != nil {
			return nil, err
		}
		if found {
			answer.AsksForTrust = service.asksForTrust(terminalID, session, service.transcripts.Transcript(session.ProviderIdentifier, session.ProviderSessionIdentifier))
		}
		if !answer.AsksForTrust {
			answer.Menu = service.asksInTerminal(terminalID)
		}
		if answer.AsksForTrust || answer.Menu != nil || len(answer.Requests) > 0 {
			awaited = append(awaited, answer)
		}
	}
	sort.Slice(awaited, func(first, second int) bool { return awaited[first].TerminalID < awaited[second].TerminalID })
	return awaited, nil
}
