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

	"github.com/overdrive-app/overdrive/src/shared/process"
)

// Runner runs git commands inside a single working directory.
type Runner struct {
	workingDirectory string
	// options go before the arguments of every command.
	options []string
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
		return protection.run(ctx, runner.workingDirectory, input, arguments)
	}
	return execute(ctx, runner.workingDirectory, input, invocation{arguments: arguments})
}

func execute(ctx context.Context, directory string, input io.Reader, invocation invocation) (string, error) {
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

	var standardOutput bytes.Buffer
	var standardError bytes.Buffer
	command.Stdout = &standardOutput
	command.Stderr = &standardError

	err := command.Run()
	output := invocation.told(standardOutput.String())
	if err != nil {
		return output, &CommandError{
			Arguments: invocation.arguments,
			Output:    strings.TrimSpace(invocation.told(standardError.String()) + "\n" + output),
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
