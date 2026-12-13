package schedules

// TaskRequest describes the task a run creates.
type TaskRequest struct {
	// ScheduleID is the schedule that runs.
	ScheduleID               string
	ProjectID                string
	Title                    string
	ProviderIdentifier       string
	ContextProfileIdentifier string
	Prompt                   string
}

// TaskStarter creates a task in its own worktree and starts its agent.
type TaskStarter interface {
	StartTask(request TaskRequest) (string, error)
}

// AgentCatalog tells which agents can be given a prompt at launch.
type AgentCatalog interface {
	SupportsPrompt(providerIdentifier string) bool
}

// WorkGate holds back the work agents start without the user, such as while a
// usage limit is nearly used up.
type WorkGate interface {
	// Paused tells why the agent should not start now, when it should not.
	Paused(providerIdentifier string) (string, bool)
}
