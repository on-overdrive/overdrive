// Package gitcommand runs the system git command line interface. overdrive
// uses the installed git binary instead of a library so that credential
// helpers, SSH configuration and hooks behave exactly like the user expects.
package gitcommand

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/process"
)

// Runner runs git commands inside a single working directory.
type Runner struct {
	workingDirectory string
	// options go before the arguments of every command.
	options []string
	// hookless tells that the options turn the hooks off.
	hookless bool
	// target is the worktree the commands write, when it is another one.
	target string
}

// NewRunner returns a runner for the given working directory.
func NewRunner(workingDirectory string) *Runner {
	return &Runner{workingDirectory: workingDirectory}
}

// WorkingDirectory returns the directory the commands run in.
func (runner *Runner) WorkingDirectory() string {
	return runner.workingDirectory
}

// Run executes git with the arguments and returns its standard output.
func (runner *Runner) Run(ctx context.Context, arguments ...string) (string, error) {
	return runner.RunWithInput(ctx, nil, arguments...)
}

// RunWithInput executes git with the arguments, feeding input to its standard
// input, and returns its standard output.
func (runner *Runner) RunWithInput(ctx context.Context, input io.Reader, arguments ...string) (string, error) {
	output, err := runner.run(ctx, input, slices.Concat(runner.options, arguments))
	var commandError *CommandError
	if errors.As(err, &commandError) {
		// What the caller asked for, without what was added to it.
		commandError.Arguments = arguments
	}
	return output, err
}

func (runner *Runner) run(ctx context.Context, input io.Reader, arguments []string) (string, error) {
	if protection := currentProtection.Load(); protection.covers(runner.workingDirectory) {
		return protection.run(ctx, runner, input, arguments)
	}
	return execute(ctx, runner.workingDirectory, input, invocation{arguments: arguments})
}

type stoppingChildren struct{}

// closingDelay is how long what a command started may hold its output, once the
// command ended or was stopped: a process may leave its group, or start just as
// the others are stopped.
const closingDelay = 5 * time.Second

// StoppingChildren returns a context whose end also stops what the commands
// started, such as a hook or ssh. They hold its output, so a command stopped
// alone is waited for as long as they last. It keeps them from asking anything
// in the terminal Overdrive was started from, so it is for work nobody attends.
func StoppingChildren(ctx context.Context) context.Context {
	return context.WithValue(ctx, stoppingChildren{}, true)
}

func execute(ctx context.Context, directory string, input io.Reader, invocation invocation) (string, error) {
	return finish(prepare(ctx, directory, input, invocation), invocation.arguments, invocation.restore)
}

func prepare(ctx context.Context, directory string, input io.Reader, invocation invocation) *exec.Cmd {
	// Deep Java and node trees exceed the 260 characters Windows allows by
	// default once nested in a worktree directory; elsewhere git ignores it.
	command := exec.CommandContext(ctx, "git", append([]string{"-c", "core.longpaths=true"}, invocation.arguments...)...)
	command.Dir = directory
	command.Env = append(os.Environ(),
		"LC_ALL=C",
		"GIT_TERMINAL_PROMPT=0",
	)
	command.Env = append(command.Env, invocation.environment...)
	command.Stdin = input
	process.HideConsoleWindow(command)
	if ctx.Value(stoppingChildren{}) != nil {
		process.StopWithChildren(command)
		command.WaitDelay = closingDelay
	}
	return command
}

// finish runs a command and returns its output, once restore gave it the paths
// it would have without protection; nil leaves it as it is.
func finish(command *exec.Cmd, arguments []string, restore func(output string) string) (string, error) {
	if restore == nil {
		restore = func(output string) string { return output }
	}
	var standardOutput bytes.Buffer
	var standardError bytes.Buffer
	command.Stdout = &standardOutput
	command.Stderr = &standardError

	err := command.Run()
	if errors.Is(err, exec.ErrWaitDelay) {
		// The command succeeded, and left something that holds its output.
		err = nil
	}
	output := restore(standardOutput.String())
	if err != nil {
		return output, &CommandError{
			Arguments: arguments,
			Output:    strings.TrimSpace(restore(standardError.String()) + "\n" + output),
			Err:       err,
		}
	}
	return output, nil
}

// CommandError describes a failed git invocation.
type CommandError struct {
	Arguments []string
	Output    string
	Err       error
}

func (commandError *CommandError) Error() string {
	return fmt.Sprintf("git %s: %v: %s",
		strings.Join(commandError.Arguments, " "),
		commandError.Err,
		commandError.Output,
	)
}

// Reason returns what git said went wrong: its first error, else its fatal
// message, else its first line. A failed checkout repeats one error per file.
func (commandError *CommandError) Reason() string {
	var firstError, fatal, firstLine string
	for _, line := range strings.Split(commandError.Output, "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "":
		case strings.HasPrefix(line, "fatal: "):
			fatal = strings.TrimPrefix(line, "fatal: ")
		case firstError == "" && strings.HasPrefix(line, "error: "):
			firstError = strings.TrimPrefix(line, "error: ")
		case firstLine == "":
			firstLine = line
		}
	}
	for _, candidate := range []string{firstError, fatal, firstLine} {
		if candidate != "" {
			return candidate
		}
	}
	return ""
}

func (commandError *CommandError) Unwrap() error {
	return commandError.Err
}
