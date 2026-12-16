package domain

// AgentWork tells what started an agent, which can choose its model.
type AgentWork string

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
