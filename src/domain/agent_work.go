package domain

// AgentWork tells what started an agent, which can choose its model.
type AgentWork string

// ModelChoice is the model and the effort chosen for one agent; an empty one
// keeps what the settings give its kind of work.
type ModelChoice struct {
	Model  string `json:"model" yaml:"model,omitempty"`
	Effort string `json:"effort" yaml:"effort,omitempty"`
}

// Kinds of work.
const (
	// AgentWorkUser is an agent the user started.
	AgentWorkUser AgentWork = ""
	// AgentWorkSchedule is the agent of a scheduled task.
	AgentWorkSchedule AgentWork = "schedule"
	// AgentWorkBot is a conversation with a bot, or one it holds on its own.
	AgentWorkBot AgentWork = "bot"
	// AgentWorkReview is an agent briefed to review a pull request.
	AgentWorkReview AgentWork = "review"
	// AgentWorkTriage sorts the changes of a task for their review.
	AgentWorkTriage AgentWork = "triage"
)
