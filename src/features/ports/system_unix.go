//go:build !windows

package ports

import (
	"context"
	"errors"
	"os/exec"
	"syscall"
)

func readListeners(ctx context.Context) ([]Listener, error) {
	output, err := run(ctx, "lsof", "-nP", "-iTCP", "-sTCP:LISTEN", "-F", "pcn")
	// lsof exits with 1 when nothing listens.
	var exitError *exec.ExitError
	if errors.As(err, &exitError) && exitError.ExitCode() == 1 && output == "" {
		return []Listener{}, nil
	}
	if err != nil {
		return nil, err
	}
	return parseLsof(output), nil
}

func stopProcess(_ context.Context, processID int) error {
	return syscall.Kill(processID, syscall.SIGKILL)
}

func stopProcessAsAdministrator(int) error {
	return errors.New("only Windows asks for an administrator here")
}

// consoleText reads the output of a command, in UTF-8 outside of Windows.
func consoleText(output []byte) string {
	return string(output)
}
