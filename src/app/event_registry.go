package app

import (
	"github.com/gouvern-ai/gouvern-ai/src/domain"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Registering the events lets the binding generator emit their TypeScript
// types and lets Wails check the payload of every emitted event.
func init() {
	application.RegisterEvent[domain.TerminalOutputEvent](domain.EventTerminalOutput)
	application.RegisterEvent[domain.TerminalExitedEvent](domain.EventTerminalExited)
}
