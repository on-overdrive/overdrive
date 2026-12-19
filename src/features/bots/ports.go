package bots

import "github.com/overdrive-app/overdrive/src/domain"

// Projects registers the folders of the bots as hidden projects.
type Projects interface {
	// AddHidden registers a folder as a project the sidebar does not list.
	AddHidden(path string) (domain.Project, error)
	Remove(projectID string) error
}

// AgentStart describes an agent to run in a terminal of the workspace of a
// bot.
type AgentStart struct {
	TaskID             string
	TerminalID         string
	ProviderIdentifier string
	Prompt             string
	// SessionID is the session to resume, empty for a new conversation.
	SessionID string
	// Settings are the model, profile and MCP servers the agent starts with.
	Settings AgentSettings
}

// Workspaces runs the agents of the bots in the workspace of their folder.
type Workspaces interface {
	// Ensure returns the workspace of the folder of a project, created when
	// missing, titled after the bot.
	Ensure(projectID string, title string) (domain.Task, error)
	StartAgent(request AgentStart) error
	// Running reports whether the agent of a terminal runs.
	Running(terminalID string) bool
	// Busy reports whether the agent of a terminal works, or waits for an
	// answer of the user.
	Busy(taskID string, terminalID string) bool
	// Stop ends the agent of a terminal.
	Stop(terminalID string) error
}

// Schedules removes the scheduled tasks a conversation created.
type Schedules interface {
	Delete(scheduleID string) error
}

// FolderTrust tells an agent that the user trusts the folder of a bot, so
// it starts there without a question no chat can answer.
type FolderTrust interface {
	Trust(providerIdentifier string, folder string) error
}

// Sessions lists the sessions of the agents of a workspace.
type Sessions interface {
	List(taskID string) ([]domain.AgentSession, error)
	Delete(sessionID string) error
}
