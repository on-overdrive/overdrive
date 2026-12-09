// Package assistant asks a coding agent to write the global scripts and the
// worktree hooks the user describes. The agent only proposes: nothing is
// saved or run here.
package assistant

import "github.com/overdrive-app/overdrive/src/shared/oneshot"

// Command is how an agent answers one question given on its standard input.
type Command = oneshot.Command

// Agents gives the command of an agent; it fails for an agent that cannot
// answer a single question.
type Agents interface {
	Command(providerIdentifier string) (Command, error)
}

// Projects tells where the repository of a project is.
type Projects interface {
	Directory(projectID string) (string, error)
}

// Terminals gives what a terminal printed and how its process ended.
type Terminals interface {
	Output(terminalID string) (TerminalOutput, error)
}

// TerminalOutput is the plain text a terminal printed, the end last.
type TerminalOutput struct {
	Text     string
	Running  bool
	ExitCode int
}
