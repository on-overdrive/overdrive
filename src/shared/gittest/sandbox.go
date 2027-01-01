package gittest

import (
	"context"
	"os"
	"os/exec"
)

// sandboxMark tells the planted programs that they run in a sandbox.
const sandboxMark = "OVERDRIVE_PLANTED_SANDBOX"

// Confined is the name Ran gives a program that ran in a sandbox.
func Confined(program string) string { return program + "-confined" }

// Sandbox stands for a real one, which cannot start inside another: it only
// marks what runs in it.
type Sandbox struct {
	// Unavailable is why it does not start; nil when it does.
	Unavailable error
}

// Try tells whether the sandbox starts.
func (sandbox Sandbox) Try(context.Context) error { return sandbox.Unavailable }

// Apply has a command run in the sandbox.
func (sandbox Sandbox) Apply(command *exec.Cmd) (func() error, error) {
	if sandbox.Unavailable != nil {
		return nil, sandbox.Unavailable
	}
	if command.Env == nil {
		command.Env = os.Environ()
	}
	command.Env = append(command.Env, sandboxMark+"=1")
	return func() error { return nil }, nil
}
