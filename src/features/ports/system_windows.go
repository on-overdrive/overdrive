//go:build windows

package ports

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/overdrive-app/overdrive/src/shared/elevation"
	"golang.org/x/sys/windows"
)

func readListeners(ctx context.Context) ([]Listener, error) {
	listeners := []Listener{}
	for _, protocol := range []string{"TCP", "TCPv6"} {
		output, err := run(ctx, "netstat", "-ano", "-p", protocol)
		if err != nil {
			return nil, err
		}
		listeners = append(listeners, parseNetstat(output)...)
	}
	output, err := run(ctx, "tasklist", "/fo", "csv", "/nh")
	if err != nil {
		return nil, err
	}
	names := parseTasklist(output)
	for index := range listeners {
		listeners[index].ProcessName = names[listeners[index].ProcessID]
	}
	return listeners, nil
}

// stopProcess ends the process tree: a build tool or a shell often listens
// through a child process.
func stopProcess(ctx context.Context, processID int) error {
	_, err := run(ctx, "taskkill", taskkillParameters(processID)...)
	if err == nil {
		return nil
	}
	// What taskkill says depends on the language of Windows: ask the system.
	switch stateOf(processID) {
	case processGone:
		return nil
	case processProtected:
		return errNeedsAdministrator
	default:
		return err
	}
}

func taskkillParameters(processID int) []string {
	return []string{"/PID", strconv.Itoa(processID), "/T", "/F"}
}

const (
	elevatedStopTimeout  = 10 * time.Second
	elevatedStopInterval = 100 * time.Millisecond
)

// stopProcessAsAdministrator asks the user for the rights, then waits for the
// process to end: nothing else tells whether an elevated command worked.
func stopProcessAsAdministrator(processID int) error {
	if err := elevation.Run("taskkill.exe", strings.Join(taskkillParameters(processID), " "), false); err != nil {
		return err
	}
	for deadline := time.Now().Add(elevatedStopTimeout); time.Now().Before(deadline); time.Sleep(elevatedStopInterval) {
		if stateOf(processID) == processGone {
			return nil
		}
	}
	return errors.New("it still runs, even for an administrator")
}

type processState int

const (
	processStoppable processState = iota
	processProtected
	processGone
)

func stateOf(processID int) processState {
	handle, err := windows.OpenProcess(windows.PROCESS_TERMINATE, false, uint32(processID))
	switch {
	case err == nil:
		_ = windows.CloseHandle(handle)
		return processStoppable
	case errors.Is(err, windows.ERROR_ACCESS_DENIED):
		return processProtected
	case errors.Is(err, windows.ERROR_INVALID_PARAMETER):
		return processGone
	default:
		return processStoppable
	}
}

// oemCodePage is the encoding console programs write in, such as 850 in
// French, whatever Windows uses elsewhere.
const oemCodePage = 1

// consoleText reads the output of a command of Windows.
func consoleText(output []byte) string {
	if len(output) == 0 || utf8.Valid(output) {
		return string(output)
	}
	size, err := windows.MultiByteToWideChar(oemCodePage, 0, &output[0], int32(len(output)), nil, 0)
	if err != nil || size == 0 {
		return string(output)
	}
	wide := make([]uint16, size)
	if _, err := windows.MultiByteToWideChar(oemCodePage, 0, &output[0], int32(len(output)), &wide[0], size); err != nil {
		return string(output)
	}
	return windows.UTF16ToString(wide)
}
