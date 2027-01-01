package sshconnections

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/process"
)

// Time limits of commands and copies.
const (
	defaultCommandTimeout = 2 * time.Minute
	defaultCopyTimeout    = 10 * time.Minute
	maximumTimeout        = 30 * time.Minute
)

// maximumStreamSize caps the output and the errors handed back to an agent.
const maximumStreamSize = 256 * 1024

// boundedTimeout applies the default when none is given, and the maximum.
func boundedTimeout(requested time.Duration, fallback time.Duration) time.Duration {
	if requested <= 0 {
		return fallback
	}
	return min(requested, maximumTimeout)
}

// execute runs ssh or scp without input, with variables added to the
// environment, and returns what it printed and how
// it ended. A command that ran and failed is a result, not an error.
func execute(ctx context.Context, arguments []string, environment map[string]string, timeout time.Duration) (CommandResult, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	command := exec.CommandContext(ctx, arguments[0], arguments[1:]...)
	process.HideConsoleWindow(command)
	command.Env = extendedEnvironment(environment)
	output := &boundedBuffer{limit: maximumStreamSize}
	errorOutput := &boundedBuffer{limit: maximumStreamSize}
	command.Stdout = output
	command.Stderr = errorOutput

	err := command.Run()
	result := CommandResult{
		Output:    output.String(),
		Errors:    errorOutput.String(),
		Truncated: output.truncated || errorOutput.truncated,
	}
	var exitError *exec.ExitError
	switch {
	case err == nil:
		return result, nil
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		result.TimedOut = true
		result.ExitCode = -1
		return result, nil
	case errors.As(err, &exitError):
		result.ExitCode = exitError.ExitCode()
		return result, nil
	case errors.Is(err, exec.ErrNotFound):
		return CommandResult{}, failures.Wrap(failures.KindExecutableMissing, arguments[0]+" is not installed", err)
	default:
		return CommandResult{}, failures.Wrap(failures.KindExecutableMissing, "could not run "+arguments[0], err)
	}
}

// extendedEnvironment adds variables to those of the application.
func extendedEnvironment(added map[string]string) []string {
	environment := os.Environ()
	for name, value := range added {
		environment = append(environment, name+"="+value)
	}
	return environment
}

// boundedBuffer keeps the first bytes written to it, up to its limit.
type boundedBuffer struct {
	buffer    bytes.Buffer
	limit     int
	truncated bool
}

func (bounded *boundedBuffer) Write(data []byte) (int, error) {
	room := bounded.limit - bounded.buffer.Len()
	if len(data) > room {
		bounded.truncated = true
		bounded.buffer.Write(data[:max(room, 0)])
		return len(data), nil
	}
	return bounded.buffer.Write(data)
}

func (bounded *boundedBuffer) String() string {
	return bounded.buffer.String()
}
