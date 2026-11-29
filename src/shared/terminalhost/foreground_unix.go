//go:build !windows

package terminalhost

import (
	"github.com/aymanbagabas/go-pty"
	"golang.org/x/sys/unix"
)

// foregroundArguments returns the command line of the process group in the
// foreground of the terminal, such as an agent the user typed in a shell.
// The descriptor is reached through Control, which keeps the terminal
// non-blocking so closing it still stops its reader.
func foregroundArguments(terminal pty.Pty) []string {
	unixTerminal, ok := terminal.(pty.UnixPty)
	if !ok {
		return nil
	}
	foregroundGroup := 0
	err := unixTerminal.Control(func(descriptor uintptr) {
		foregroundGroup, _ = unix.IoctlGetInt(int(descriptor), unix.TIOCGPGRP)
	})
	if err != nil || foregroundGroup <= 0 {
		return nil
	}
	// A job started by the shell leads its own group: the group identifier
	// is the process identifier of the command.
	return processArguments(foregroundGroup)
}
