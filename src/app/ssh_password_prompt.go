package app

import (
	"os"

	"github.com/overdrive-app/overdrive/src/features/sshconnections"
)

// IsSSHPasswordPrompt reports whether ssh runs this process to ask for the
// password of a connection.
func IsSSHPasswordPrompt() bool {
	return sshconnections.IsPasswordPrompt()
}

// RunSSHPasswordPrompt answers ssh and returns the exit code.
func RunSSHPasswordPrompt(arguments []string) int {
	return sshconnections.AnswerPasswordPrompt(arguments, os.Stdout)
}
