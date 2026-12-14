package ports

import (
	"context"
	"os/exec"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/process"
)

func run(ctx context.Context, name string, arguments ...string) (string, error) {
	command := exec.CommandContext(ctx, name, arguments...)
	process.HideConsoleWindow(command)
	output, err := command.CombinedOutput()
	if err != nil {
		return "", commandFailure(err, consoleText(output))
	}
	return consoleText(output), nil
}

type commandError struct {
	cause  error
	output string
}

func (failure *commandError) Error() string {
	if failure.output != "" {
		return failure.output
	}
	return failure.cause.Error()
}

func (failure *commandError) Unwrap() error {
	return failure.cause
}

func commandFailure(err error, output string) error {
	return &commandError{cause: err, output: strings.TrimSpace(output)}
}
