package gitcommand

import (
	"context"
	"errors"
	"io"
	"os/exec"
	"slices"
	"sync/atomic"
)

// Protection tells in which folders git runs no program the repository sets up
// with the rights of Overdrive, such as a hook, a filter or a file monitor. An
// agent in a sandbox may have written both the program and the configuration
// that names it, and Overdrive runs git outside that sandbox.
type Protection struct {
	// Applies tells whether the commands in a folder are protected.
	Applies func(directory string) bool
	// Exposed tells whether an agent in a sandbox may write to a path; nil when it
	// may write to none.
	Exposed func(path string) bool
	// Confine returns the sandbox for the commands that write files, whose hooks
	// and filters are wanted; nil when there is none.
	Confine func(workplace Workplace) (Sandbox, error)
	// Guarded are the files and folders of a worktree its sandbox keeps from
	// changing, since they name programs to run.
	Guarded []string
	// Folder holds the configurations the protected commands use instead of those
	// of the repositories. Agents must not write there.
	Folder string
}

// Workplace is where a command that writes files works.
type Workplace struct {
	// Directory is the root of the checkout the command starts from.
	Directory string
	// Target is the worktree it writes instead of that one; empty for none.
	Target string
	// TemporaryFolder is for the command alone.
	TemporaryFolder string
}

// Sandbox confines a command.
type Sandbox interface {
	// Try returns why the sandbox does not start.
	Try(ctx context.Context) error
	// Apply has a command that did not start yet run confined. The function it
	// returns has to be called once the command ended.
	Apply(command *exec.Cmd) (func() error, error)
}

// currentProtection is shared by every runner, so that no caller can forget it.
var currentProtection atomic.Pointer[protection]

type protection struct {
	Protection
	configurations *ownedConfigurations
}

// Protect protects the commands of every runner from now on; nil stops
// protecting them.
func Protect(wanted *Protection) {
	if wanted == nil {
		currentProtection.Store(nil)
		return
	}
	currentProtection.Store(&protection{Protection: *wanted, configurations: newOwnedConfigurations(wanted.Folder)})
}

// Protected reports whether the commands in a folder are protected.
func Protected(directory string) bool {
	return currentProtection.Load().covers(directory)
}

func (protection *protection) covers(directory string) bool {
	return protection != nil && protection.Applies(directory)
}

func (protection *protection) exposes(path string) bool {
	return protection.Exposed != nil && protection.Exposed(path)
}

// invocation is how git runs: its arguments, and the variables it gets besides
// those of Overdrive.
type invocation struct {
	arguments   []string
	environment []string
	// restore gives the output the paths it would have without protection; nil
	// leaves it as it is.
	restore func(output string) string
}

// run executes a command in a protected folder.
func (protection *protection) run(ctx context.Context, runner *Runner, input io.Reader, arguments []string) (string, error) {
	directory, position := runner.workingDirectory, commandPosition(arguments)
	command := arguments[position:]
	switch {
	case reads(command):
		invocation, err := protection.reading(ctx, directory, arguments, position)
		if err != nil {
			return "", err
		}
		return execute(ctx, directory, input, invocation)
	case isOneOf(command, networkCommands):
		if command[0] == "push" && !runner.hookless {
			if err := protection.checkPush(ctx, runner, arguments, position); err != nil {
				return "", err
			}
		}
		return protection.reach(ctx, directory, arguments, position)
	case isOneOf(command, []string{"branch"}):
		return protection.change(ctx, directory, arguments, nil)
	case isPlain(command):
		return execute(ctx, directory, input, invocation{arguments: arguments})
	case isOneOf(command, []string{"pull"}):
		return "", errors.New("a pull both reaches a remote and writes files: a protected one has to be a fetch, then a merge or a rebase")
	case isOneOf(command, ownedCommands), runner.hookless && isOneOf(command, []string{"commit"}):
		// Without its hooks, a commit runs nothing of the repository.
		invocation, err := protection.owned(ctx, directory, arguments)
		if err != nil {
			return "", err
		}
		return execute(ctx, directory, input, invocation)
	default:
		return protection.confined(ctx, runner, input, arguments)
	}
}

func isOneOf(command []string, names []string) bool {
	return len(command) > 0 && slices.Contains(names, command[0])
}

// commandPosition is where the command is among the arguments, after the
// settings given to git itself.
func commandPosition(arguments []string) int {
	position := 0
	for position+1 < len(arguments) && arguments[position] == "-c" {
		position += 2
	}
	return position
}
