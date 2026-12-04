package app

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/overdrive-app/overdrive/src/features/cli"
	"github.com/overdrive-app/overdrive/src/features/updates"
	"github.com/overdrive-app/overdrive/src/shared/applicationpaths"
)

// commandLineVariable gives agents the path of this executable, which is not
// on the PATH when installed as a macOS application.
const commandLineVariable = "OVERDRIVE_CLI"

// IsCommandLine reports whether the first argument asks for a command rather
// than the window.
func IsCommandLine(argument string) bool {
	return cli.IsCommand(argument)
}

// RunCommandLine implements `overdrive <command> <action>`, which drives the
// running application, and returns the exit code.
func RunCommandLine(arguments []string) int {
	paths, err := applicationpaths.Resolve()
	if err != nil {
		fmt.Fprintln(os.Stderr, "overdrive: "+err.Error())
		return 1
	}
	streams := cli.Streams{Input: os.Stdin, Output: os.Stdout, Errors: os.Stderr}
	// `overdrive mcp` serves the tools of Overdrive to an agent over MCP.
	if len(arguments) > 0 && arguments[0] == cli.MCPCommand {
		return cli.RunMCPServer(paths.CommandLineConnectionFile(), updates.Version, streams)
	}
	return cli.Run(arguments, paths.CommandLineConnectionFile(), streams)
}

// exposeCommandLine lets the processes started by the application, agents
// first, run `overdrive`. The directory goes last on the PATH so it shadows
// nothing.
func exposeCommandLine(executable string) {
	if executable == "" {
		return
	}
	_ = os.Setenv(commandLineVariable, executable)
	directory := filepath.Dir(executable)
	entries := filepath.SplitList(os.Getenv("PATH"))
	for _, entry := range entries {
		if entry == directory {
			return
		}
	}
	_ = os.Setenv("PATH", strings.Join(append(entries, directory), string(os.PathListSeparator)))
}
