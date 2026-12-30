package conversations

import "github.com/overdrive-app/overdrive/src/domain"

// SessionSource finds the latest agent session of a terminal.
type SessionSource interface {
	LatestSession(taskID string, terminalID string) (domain.AgentSession, bool, error)
}

// TranscriptLocator returns the file an agent records a session in, empty
// when it keeps none or has not saved it yet.
type TranscriptLocator interface {
	Transcript(providerIdentifier string, sessionIdentifier string) string
}

// RemoteSessionLocator returns the page of a running session on the web, empty
// while its remote control is off or when the agent has none.
type RemoteSessionLocator interface {
	RemoteSessionURL(providerIdentifier string, sessionIdentifier string) string
}

// RunningCommandSource tells the commands a running session runs in a shell.
type RunningCommandSource interface {
	RunningShellCommands(providerIdentifier string, sessionIdentifier string) []string
}

// SubagentTokenSource counts the tokens used in the transcript of a subagent.
type SubagentTokenSource interface {
	TranscriptTokens(transcript string) SubagentTokens
}

// TerminalWriter types into the terminal of an agent and reads what it
// printed: the recent output, with its escape sequences, and the offset of
// its end in all the terminal ever printed.
type TerminalWriter interface {
	Write(terminalID string, data string) error
	Output(terminalID string) ([]byte, int64, error)
}

// WorktreeSource finds the worktree of a task, where its files are mentioned
// from and its project commands are read.
type WorktreeSource interface {
	WorktreePath(taskID string) (string, error)
}

// RunningAgentSource lists the terminals whose agent runs, with their task.
type RunningAgentSource interface {
	RunningAgents() map[string]string
}
