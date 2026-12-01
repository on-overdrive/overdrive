//go:build windows

package terminalhost

import (
	"os/exec"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const supported = true

// detach starts the host without a console, in its own process group and out
// of a job that would end it with the application, as launchers often do.
func detach(command *exec.Cmd) {
	flags := uint32(windows.DETACHED_PROCESS | windows.CREATE_NO_WINDOW | windows.CREATE_NEW_PROCESS_GROUP)
	if jobEndsChildren() {
		flags |= windows.CREATE_BREAKAWAY_FROM_JOB
	}
	command.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags, HideWindow: true}
}

// jobEndsChildren reports whether the job of the application, if any, would
// end the host with it. Asking to break away from a job that forbids it
// fails, so it is asked only when needed.
func jobEndsChildren() bool {
	var information windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	err := windows.QueryInformationJobObject(0, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&information)), uint32(unsafe.Sizeof(information)), nil)
	if err != nil {
		return false
	}
	return information.BasicLimitInformation.LimitFlags&windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE != 0
}

// closesOnExit ends the output when the process exits: a pseudo console keeps
// it open until closed.
const closesOnExit = true
