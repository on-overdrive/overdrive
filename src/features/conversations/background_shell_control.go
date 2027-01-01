package conversations

import (
	"errors"
	"io"
	"io/fs"
	"os"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/terminaltext"
)

// How much of the end of what a background command printed is shown.
const (
	shellOutputBytes = 64 * 1024
	shellOutputLines = 400
)

// BackgroundShellDetails is what a background command runs and printed.
type BackgroundShellDetails struct {
	// Script is the whole command, as the shell runs it.
	Script    string `json:"script"`
	StartedAt string `json:"startedAt"`
	// Output is the end of what it printed, as plain text.
	Output string `json:"output"`
}

// InspectBackgroundShell returns the command of a background shell of the
// agent of a terminal, with the latest of what it printed.
func (service *Service) InspectBackgroundShell(terminalID string, shellID string) (BackgroundShellDetails, error) {
	_, shell, err := service.trackedShell(terminalID, shellID)
	if err != nil {
		return BackgroundShellDetails{}, err
	}
	output, err := endOfFile(shell.outputPath, shellOutputBytes)
	if err != nil {
		return BackgroundShellDetails{}, err
	}
	return BackgroundShellDetails{
		Script:    shell.script,
		StartedAt: shell.startedAt,
		Output:    terminaltext.LastLines(terminaltext.Plain(output), shellOutputLines, shellOutputBytes),
	}, nil
}

// StopBackgroundShell ends a background command of the agent of a terminal,
// with the processes it started. The agent goes on, and is told it ended.
func (service *Service) StopBackgroundShell(terminalID string, shellID string) error {
	tracking, shell, err := service.trackedShell(terminalID, shellID)
	if err != nil {
		return err
	}
	if shell.outputPath == "" {
		return failures.New(failures.KindNotFound, "the process of this shell cannot be found")
	}
	if err := stopWritersOf(shell.outputPath); err != nil {
		return err
	}
	// The transcript tells the end only once the agent reads of it.
	tracking.mutex.Lock()
	defer tracking.mutex.Unlock()
	tracking.end(shellID)
	service.publishShells(tracking.taskID, terminalID, tracking.running())
	return nil
}

func (service *Service) trackedShell(terminalID string, shellID string) (*shellTracking, trackedShell, error) {
	service.mutex.Lock()
	tracking := service.shells[terminalID]
	service.mutex.Unlock()
	if tracking != nil {
		tracking.mutex.Lock()
		defer tracking.mutex.Unlock()
		for _, shell := range tracking.shells {
			if shell.ID == shellID {
				return tracking, shell, nil
			}
		}
	}
	return nil, trackedShell{}, failures.New(failures.KindNotFound, "this shell no longer runs")
}

// endOfFile reads the last bytes of a file, none when it does not exist.
func endOfFile(path string, maximum int64) ([]byte, error) {
	if path == "" {
		return nil, nil
	}
	file, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	information, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if _, err := file.Seek(max(0, information.Size()-maximum), io.SeekStart); err != nil {
		return nil, err
	}
	return io.ReadAll(io.LimitReader(file, maximum))
}
