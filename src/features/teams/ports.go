// Package teams lets the agents of one change, spread over several projects,
// work together: the lead hears from the agents it started, and any of them
// can wait for a signal another raises. It also tells the agents that work in
// a same folder about each other.
package teams

import "github.com/overdrive-app/overdrive/src/domain"

// Publisher tells the frontend what happens between the agents.
type Publisher interface {
	Publish(name string, payload any)
}

// Tasks reads the tasks.
type Tasks interface {
	Find(taskID string) (domain.Task, error)
	List() ([]domain.Task, error)
	// ProjectName returns the name of a project, or an empty string.
	ProjectName(projectID string) string
}

// SaidMessage is something an agent said.
type SaidMessage struct {
	Text string
	// Time tells one message from another; empty when unknown.
	Time string
}

// Recipient is an agent to write to.
type Recipient struct {
	TaskID string
	// TerminalID is the terminal of the agent; empty for the first of the task.
	TerminalID string
}

// WorkingAgent is an agent in the middle of a turn.
type WorkingAgent struct {
	Recipient Recipient
	// Name is how the user knows it, such as "Claude Code".
	Name string
	// SessionID tells a new conversation in the same terminal from the last.
	SessionID string
}

// Agents reaches the agents of the tasks.
type Agents interface {
	// Working reports whether the first agent of a task is in the middle of a turn.
	Working(taskID string) bool
	// LastMessage returns the last thing the first agent of a task said; empty when its
	// conversation cannot be read.
	LastMessage(taskID string) SaidMessage
	// WorkingIn returns the agents of a task in the middle of a turn.
	WorkingIn(task domain.Task) ([]WorkingAgent, error)
	// LastRequest returns the last thing the user asked an agent; empty when
	// its conversation cannot be read.
	LastRequest(agent Recipient) SaidMessage
	// CanBeTold reports whether Tell ever reaches this agent.
	CanBeTold(recipient Recipient) bool
	// Tell writes a message to the agent. It reports false, without an error,
	// when the message should be sent again later.
	Tell(recipient Recipient, message string) (bool, error)
}
