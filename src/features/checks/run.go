package checks

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/confinement"
	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
	"github.com/overdrive-app/overdrive/src/shared/process"
	"github.com/overdrive-app/overdrive/src/shared/terminaltext"
)

const (
	// timeLimit stops checks that hang.
	timeLimit = 15 * time.Minute
	// closingDelay is how long the output may stay open once they are stopped.
	closingDelay = 5 * time.Second
	// The end of the output is kept, where tools tell what failed.
	maximumOutput = 64 * 1024
	// The agent and the history get less of it, once it is plain text.
	maximumReportLines = 200
	maximumReportSize  = 16 * 1024
)

// Request tells what to check, and where.
type Request struct {
	ProjectID string
	Directory string
	// Command runs the command of the project.
	Command bool
	// LatestBase first merges the latest state of the first of the bases there
	// is into the branch. They are asked for only then: finding them may take
	// a call to the forge.
	LatestBase bool
	Bases      func() (Candidates, error)
	// Sandbox is that of the agent whose work is checked; nil when it has none.
	Sandbox *Sandbox
}

// Outcome is what the checks gave.
type Outcome struct {
	Passed bool
	// Changed tells that the files of the worktree changed meanwhile.
	Changed bool
	// Output is the end of what they printed, as plain text.
	Output string
	Base   Base
	// Unconfined tells that the command ran outside the sandbox of the agent,
	// as the user allowed.
	Unconfined bool
}

// Run runs the checks of a project in a worktree, until they end or the
// context is cancelled, on the branch or on its merge with its base. It is a
// package function, so the interface cannot run a command through it.
func Run(ctx context.Context, service *Service, request Request) (Outcome, error) {
	ctx = gitcommand.StoppingChildren(ctx)
	outcome := Outcome{Passed: true}
	if request.LatestBase {
		var err error
		if outcome.Base, err = bringBase(ctx, request.git(), request.Bases); err != nil {
			return Outcome{}, fmt.Errorf("bringing in the latest base: %w", err)
		}
		if outcome.Base.stops() {
			outcome.Passed = false
			return outcome, nil
		}
	}
	if request.Command {
		base := outcome.Base
		var err error
		if outcome, err = check(ctx, service, request); err != nil {
			return Outcome{}, err
		}
		outcome.Base = base
	}
	if outcome.Passed && !outcome.Changed {
		outcome.Base.publish(ctx, request.git())
	}
	if err := ctx.Err(); err != nil {
		// Nobody hears of this run: the next one tells of its merge.
		return Outcome{}, err
	}
	outcome.Base.noteTold(ctx, request.git())
	return outcome, nil
}

func check(ctx context.Context, service *Service, request Request) (Outcome, error) {
	command, err := service.Command(request.ProjectID)
	if err != nil {
		return Outcome{}, err
	}
	if command == "" {
		return Outcome{}, failures.New(failures.KindInvalidInput, "this project has no checks")
	}
	before, err := fingerprint(ctx, request.git(), request.Directory)
	if err != nil {
		return Outcome{}, err
	}
	outcome, err := request.execute(ctx, command)
	if err != nil {
		return Outcome{}, err
	}
	after, err := fingerprint(ctx, request.git(), request.Directory)
	if err != nil {
		return Outcome{}, err
	}
	outcome.Changed = before != after
	return outcome, nil
}

// execute runs a script in a directory, in a sandbox unless it is nil.
func execute(ctx context.Context, script string, directory string, limit time.Duration, confined *confinement.Command) (Outcome, error) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	arguments := shellCommand(script)
	command := exec.CommandContext(ctx, arguments[0], arguments[1:]...)
	command.Dir = directory
	command.Env = append(os.Environ(), "PATH="+executablelookup.SearchPath())
	command.WaitDelay = closingDelay
	process.HideConsoleWindow(command)
	process.StopWithChildren(command)
	output := &endOfOutput{limit: maximumOutput}
	command.Stdout, command.Stderr = output, output
	release := func() error { return nil }
	if confined != nil {
		var err error
		if release, err = confined.Apply(command); err != nil {
			return Outcome{}, fmt.Errorf("preparing the sandbox of the checks: %w", err)
		}
	}

	runError := command.Run()
	releaseError := release()
	if errors.Is(runError, exec.ErrWaitDelay) {
		// The command succeeded, and left something that holds its output.
		runError = nil
	}
	outcome := Outcome{Passed: runError == nil, Output: terminaltext.LastLines(terminaltext.Plain(output.content), maximumReportLines, maximumReportSize)}
	var exit *exec.ExitError
	switch {
	case runError == nil:
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		outcome.Output += fmt.Sprintf("\nStopped after %s.", limit)
	case ctx.Err() != nil:
		return Outcome{}, ctx.Err()
	case !errors.As(runError, &exit):
		return Outcome{}, fmt.Errorf("running the checks: %w", runError)
	}
	if releaseError != nil {
		outcome.Passed = false
		outcome.Output += "\nThe sandbox of the checks: " + releaseError.Error()
	}
	return outcome, nil
}

// shellCommand runs a script through the login shell of the user, as the run
// command of the project, so it finds the same tools and variables.
func shellCommand(script string) []string {
	if runtime.GOOS == "windows" {
		return []string{executablelookup.DefaultShell(), "-NoLogo", "-Command", script}
	}
	return []string{executablelookup.DefaultShell(), "-l", "-c", script}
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
