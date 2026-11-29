//go:build !windows

package terminalhost

import (
	"os/exec"
	"syscall"
)

const supported = true

// detach puts the host in its own session, so signals sent to the
// application do not reach it.
func detach(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}
