package main

import (
	"embed"
	"log"
	"os"

	"github.com/overdrive-app/overdrive/src/app"
)

// The frontend build output is embedded into the binary so the application
// runs as a single executable.
//
//go:embed all:frontend/dist
var frontendAssets embed.FS

func main() {
	// ssh runs the executable with its question as argument, to get the
	// password of a connection.
	if app.IsSSHPasswordPrompt() {
		os.Exit(app.RunSSHPasswordPrompt(os.Args[1:]))
	}

	// `overdrive hook <event>` is called by agent hooks to report their
	// state to the running application, without opening a window.
	if len(os.Args) > 1 && os.Args[1] == "hook" {
		app.RunHook(os.Args[2:])
		return
	}

	// The application starts `overdrive terminal-host <socket>` to run its
	// terminals in a separate process.
	if len(os.Args) > 1 && app.IsTerminalHost(os.Args[1]) {
		os.Exit(app.RunTerminalHost(os.Args[2:]))
	}

	// The sandbox of a program starts `overdrive confined-program <command>` on
	// Linux, which becomes that command.
	if len(os.Args) > 1 && app.IsConfinedProgram(os.Args[1]) {
		os.Exit(app.RunConfinedProgram(os.Args[2:]))
	}

	// `overdrive <command> <action>` drives the running application.
	if len(os.Args) > 1 && app.IsCommandLine(os.Args[1]) {
		os.Exit(app.RunCommandLine(os.Args[1:]))
	}

	if err := app.Run(frontendAssets); err != nil {
		log.Fatal(err)
	}
}
