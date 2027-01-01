package gittest

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
)

// sandboxMark tells the planted programs that they run in a sandbox.
const sandboxMark = "OVERDRIVE_PLANTED_SANDBOX"

// Confined is the name Ran gives a program that ran in a sandbox.
func Confined(program string) string { return program + "-confined" }

// Sandbox stands for a real one, which cannot start inside another: it marks
// what runs in it, and keeps it from a folder.
type Sandbox struct {
	// Closed is read only while something runs in the sandbox; empty for none.
	Closed string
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
	if sandbox.Closed == "" {
		return func() error { return nil }, nil
	}
	return sandbox.close()
}

const writeBits = 0o222

// close takes the right to write away from the user too, as the sandbox does,
// until the function it returns gives it back.
func (sandbox Sandbox) close() (func() error, error) {
	modes := map[string]fs.FileMode{}
	err := filepath.WalkDir(sandbox.Closed, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.Type()&fs.ModeSymlink != 0 {
			return err
		}
		information, err := entry.Info()
		if err == nil {
			modes[path] = information.Mode().Perm()
			err = os.Chmod(path, modes[path]&^writeBits)
		}
		return err
	})
	return func() error {
		for path, mode := range modes {
			if err := os.Chmod(path, mode); err != nil {
				return err
			}
		}
		return nil
	}, err
}
