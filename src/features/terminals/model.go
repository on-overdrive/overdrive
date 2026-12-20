// Package terminals runs processes in pseudo-terminals and streams their
// output to the frontend, where xterm.js draws them.
package terminals

import (
	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/confinement"
)

// StartOptions describes a process to start in a new terminal.
type StartOptions struct {
	// TerminalID is the identifier to use; empty generates one.
	TerminalID string
	TaskID     string
	Role       domain.TerminalRole
	Title      string
	// Command is the program and its arguments; empty starts the user's shell.
	Command          []string
	WorkingDirectory string
	// Environment holds variables added to the inherited environment.
	Environment map[string]string
	// Confinement limits where the process may write; nil leaves it free.
	Confinement *confinement.Confinement
	Columns     int
	Rows        int
}

// Description is what the frontend knows about a terminal.
type Description struct {
	// Exists is false for a terminal that never started or was closed.
	Exists           bool                `json:"exists"`
	ID               string              `json:"id"`
	TaskID           string              `json:"taskId"`
	Role             domain.TerminalRole `json:"role"`
	Title            string              `json:"title"`
	WorkingDirectory string              `json:"workingDirectory"`
	Running          bool                `json:"running"`
	ExitCode         int                 `json:"exitCode"`
	// DetectedProvider is the agent the user started in this shell, such as
	// claude typed at the prompt; empty while the shell runs anything else.
	DetectedProvider string `json:"detectedProvider"`
}

// StoppedExitCode is the exit code reported for a process Overdrive stopped,
// as a signal gives on Unix; on Windows a killed process exits with 1, which
// would read as a failure.
const StoppedExitCode = -1

// ProgramIdentifier recognises an agent from a command line and returns its
// provider identifier, or an empty string.
type ProgramIdentifier interface {
	IdentifyAgent(arguments []string) string
}

// OutputObserver watches the output of every terminal, such as the activity
// detector of the notifications feature.
type OutputObserver interface {
	ObserveOutput(terminalID string, taskID string, chunk []byte)
	ObserveExit(terminalID string, taskID string, exitCode int)
}

// Snapshot is the recent output of a terminal, encoded in base64. EndOffset is
// the position of its last byte in the whole output: the frontend skips the
// part of later output events it already received in the snapshot.
type Snapshot struct {
	Data      string `json:"data"`
	EndOffset int64  `json:"endOffset"`
	// AlreadyShown tells that a view received this output before: the
	// questions it asks the terminal have been answered.
	AlreadyShown bool `json:"alreadyShown"`
}
