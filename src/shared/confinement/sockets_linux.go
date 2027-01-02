package confinement

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/unix"
)

// landlockWithScopes is the first version of Landlock, that of Linux 6.12, which
// keeps a program from the abstract sockets opened outside its sandbox.
const landlockWithScopes = 6

// RunApart becomes the program of the arguments, kept from the abstract sockets
// opened outside its sandbox: unlike the others, they have no file to hide, and
// a program that shares the network of the computer reaches them. That of an X
// server lets it type in the windows of the user. It returns only on a failure,
// with nothing started.
//
// Where the system cannot do that, as before Linux 6.12, the program starts all
// the same, and these sockets stay in its reach.
func RunApart(arguments []string) error {
	if len(arguments) == 0 {
		return errors.New("a confined program needs a command")
	}
	path, err := exec.LookPath(arguments[0])
	if err != nil {
		return err
	}
	// The limit is that of a thread, and the program takes that of the thread
	// that starts it.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if limitsAbstractSockets() {
		if err := leaveAbstractSockets(); err != nil {
			return err
		}
	}
	return fmt.Errorf("starting %s: %w", path, syscall.Exec(path, arguments, os.Environ()))
}

// limitsAbstractSockets reports whether the system can keep a program from
// them.
func limitsAbstractSockets() bool {
	version, _, failure := unix.Syscall(unix.SYS_LANDLOCK_CREATE_RULESET, 0, 0, unix.LANDLOCK_CREATE_RULESET_VERSION)
	return failure == 0 && version >= landlockWithScopes
}

// leaveAbstractSockets keeps the thread, and what it starts, from the abstract
// sockets opened by others.
func leaveAbstractSockets() error {
	limits := unix.LandlockRulesetAttr{Scoped: unix.LANDLOCK_SCOPE_ABSTRACT_UNIX_SOCKET}
	descriptor, _, failure := unix.Syscall(unix.SYS_LANDLOCK_CREATE_RULESET, uintptr(unsafe.Pointer(&limits)), unsafe.Sizeof(limits), 0)
	if failure != 0 {
		return fmt.Errorf("preparing the limits of the sandbox: %w", failure)
	}
	defer func() { _ = unix.Close(int(descriptor)) }()
	if err := unix.Prctl(unix.PR_SET_NO_NEW_PRIVS, 1, 0, 0, 0); err != nil {
		return fmt.Errorf("keeping the rights of the sandbox: %w", err)
	}
	if _, _, failure := unix.Syscall(unix.SYS_LANDLOCK_RESTRICT_SELF, descriptor, 0, 0); failure != 0 {
		return fmt.Errorf("limiting the sandbox: %w", failure)
	}
	return nil
}
