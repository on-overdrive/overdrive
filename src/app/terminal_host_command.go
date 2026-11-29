package app

import (
	"fmt"
	"os"

	"github.com/overdrive-app/overdrive/src/shared/terminalhost"
)

// terminalHostCommand starts this executable as the host of the terminals.
const terminalHostCommand = "terminal-host"

// IsTerminalHost reports whether the first argument asks to host terminals.
func IsTerminalHost(argument string) bool {
	return argument == terminalHostCommand
}

// RunTerminalHost implements `overdrive terminal-host <socket>` and returns
// the exit code.
func RunTerminalHost(arguments []string) int {
	if len(arguments) != 1 {
		fmt.Fprintln(os.Stderr, "usage: overdrive "+terminalHostCommand+" <socket>")
		return 2
	}
	if err := terminalhost.Serve(arguments[0]); err != nil {
		fmt.Fprintln(os.Stderr, "overdrive: "+err.Error())
		return 1
	}
	return 0
}
