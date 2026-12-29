//go:build !windows

package process

import (
	"os/exec"
	"syscall"
)

// StopWithChildren has the context of a command stop what it started too, such
// as the tests a shell runs.
func StopWithChildren(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	command.Cancel = func() error {
		return syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
	}
}
