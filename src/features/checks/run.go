package checks

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/process"
	"github.com/overdrive-app/overdrive/src/shared/terminaltext"
)

const (
	// timeLimit stops checks that hang.
	timeLimit = 15 * time.Minute
	// closingDelay is how long the output may stay open once they are stopped.
	closingDelay = 5 * time.Second
	// The end of the output is kept, where tools tell what failed.
	maximumOutput      = 64 * 1024
	maximumOutputLines = 120
	maximumLineLength  = 400
)

// Request tells what to check, and where.
type Request struct {
	ProjectID string
	Directory string
}

// Outcome is what the checks gave.
type Outcome struct {
	Passed bool
	// Changed tells that the files of the worktree changed meanwhile.
	Changed bool
	// Output is the end of what they printed, as plain text.
	Output string
}

// Run runs the checks of a project in a worktree, until they end or the
// context is cancelled. It is a package function, so the interface cannot run
// a command through it.
func Run(ctx context.Context, service *Service, request Request) (Outcome, error) {
	command, err := service.Command(request.ProjectID)
	if err != nil {
		return Outcome{}, err
	}
	if command == "" {
		return Outcome{}, failures.New(failures.KindInvalidInput, "this project has no checks")
	}
	before, err := fingerprint(ctx, request.Directory)
	if err != nil {
		return Outcome{}, err
	}
	outcome, err := execute(ctx, command, request.Directory, timeLimit)
	if err != nil {
		return Outcome{}, err
	}
	after, err := fingerprint(ctx, request.Directory)
	if err != nil {
		return Outcome{}, err
	}
	outcome.Changed = before != after
	return outcome, nil
}

func execute(ctx context.Context, script string, directory string, limit time.Duration) (Outcome, error) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	command := exec.CommandContext(ctx, executablelookup.DefaultShell(), "-c", script)
	command.Dir = directory
	command.Env = append(os.Environ(), "PATH="+executablelookup.SearchPath())
	command.WaitDelay = closingDelay
	process.HideConsoleWindow(command)
	process.StopWithChildren(command)
	output := &endOfOutput{limit: maximumOutput}
	command.Stdout, command.Stderr = output, output

	runError := command.Run()
	outcome := Outcome{Passed: runError == nil, Output: terminaltext.LastLines(terminaltext.Plain(output.content), maximumOutputLines, maximumLineLength)}
	var exit *exec.ExitError
	switch {
	case runError == nil:
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		outcome.Output += fmt.Sprintf("\nStopped after %s.", limit)
	case ctx.Err() != nil:
		return Outcome{}, ctx.Err()
	case !errors.As(runError, &exit) && !errors.Is(runError, exec.ErrWaitDelay):
		return Outcome{}, fmt.Errorf("running the checks: %w", runError)
	}
	return outcome, nil
}

// endOfOutput keeps the end of an output, up to a limit. The command writes to
// it from one goroutine, since both its outputs are the same writer.
type endOfOutput struct {
	limit   int
	content []byte
}

func (output *endOfOutput) Write(content []byte) (int, error) {
	output.content = append(output.content, content...)
	if excess := len(output.content) - output.limit; excess > 0 {
		output.content = append(output.content[:0], output.content[excess:]...)
	}
	return len(content), nil
}
