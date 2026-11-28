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
	// `overdrive hook <event>` is called by agent hooks to report their
	// state to the running application, without opening a window.
	if len(os.Args) > 1 && os.Args[1] == "hook" {
		app.RunHook(os.Args[2:])
		return
	}

	// `overdrive <command> <action>` drives the running application.
	if len(os.Args) > 1 && app.IsCommandLine(os.Args[1]) {
		os.Exit(app.RunCommandLine(os.Args[1:]))
	}

	if err := app.Run(frontendAssets); err != nil {
		log.Fatal(err)
	}
}
