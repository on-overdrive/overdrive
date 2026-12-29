//go:build windows

package process

import (
	"os/exec"
	"strconv"
)

// StopWithChildren has the context of a command stop what it started too, such
// as the tests a shell runs.
func StopWithChildren(command *exec.Cmd) {
	command.Cancel = func() error {
		stop := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(command.Process.Pid))
		HideConsoleWindow(stop)
		return stop.Run()
	}
}
