package schedules

// TaskRequest describes the task a run creates.
type TaskRequest struct {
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
