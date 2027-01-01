package sandboxexits

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/process"
)

const (
	defaultTimeout = 2 * time.Minute
	maximumTimeout = 30 * time.Minute
	// closingDelay is how long the output may stay open once the command ended.
	closingDelay = 2 * time.Second
	// maximumStreamSize caps the output and the errors handed to an agent.
	maximumStreamSize = 256 * 1024
)

func boundedTimeout(requested time.Duration) time.Duration {
	if requested <= 0 {
		return defaultTimeout
	}
	return min(requested, maximumTimeout)
}

func execute(ctx context.Context, script string, directory string, timeout time.Duration) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	arguments := shellCommand(script)
	command := exec.CommandContext(ctx, arguments[0], arguments[1:]...)
	command.Dir = directory
	command.Env = append(os.Environ(), "PATH="+executablelookup.SearchPath())
	command.WaitDelay = closingDelay
	process.HideConsoleWindow(command)
	process.StopWithChildren(command)
	output, errorOutput := &endOfStream{limit: maximumStreamSize}, &endOfStream{limit: maximumStreamSize}
	command.Stdout, command.Stderr = output, errorOutput

	err := command.Run()
	result := Result{
		Output: string(output.content), Errors: string(errorOutput.content),
		Truncated: output.truncated || errorOutput.truncated,
	}
	var exit *exec.ExitError
	switch {
	case err == nil || errors.Is(err, exec.ErrWaitDelay):
		// The command succeeded, maybe leaving something that holds its output.
		return result, nil
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		result.TimedOut, result.ExitCode = true, -1
		return result, nil
	case ctx.Err() != nil:
		return Result{}, ctx.Err()
	case errors.As(err, &exit):
		result.ExitCode = exit.ExitCode()
		return result, nil
	default:
		return Result{}, failures.Wrap(failures.KindExecutableMissing, "could not run the command", err)
	}
}

// shellCommand runs a script through the login shell of the user, so it finds
// the same tools and variables as in their terminal.
func shellCommand(script string) []string {
	if runtime.GOOS == "windows" {
		return []string{executablelookup.DefaultShell(), "-NoLogo", "-Command", script}
	}
	return []string{executablelookup.DefaultShell(), "-l", "-c", script}
}

// endOfStream keeps the end of a stream, where commands tell what failed.
type endOfStream struct {
	limit     int
	content   []byte
	truncated bool
}

func (stream *endOfStream) Write(content []byte) (int, error) {
	stream.content = append(stream.content, content...)
	if excess := len(stream.content) - stream.limit; excess > 0 {
		stream.content = append(stream.content[:0], stream.content[excess:]...)
		stream.truncated = true
	}
	return len(content), nil
}
