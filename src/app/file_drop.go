package app

import (
	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// terminalDropAttribute is set by the interface on the elements of terminals.
const terminalDropAttribute = "data-terminal-id"

// forwardDroppedFiles tells the frontend which terminal files were dropped
// on: the web view alone does not know their paths.
func forwardDroppedFiles(bus *eventbus.Bus, window *application.WebviewWindow) {
	window.OnWindowEvent(events.Common.WindowFilesDropped, func(event *application.WindowEvent) {
		target := event.Context().DropTargetDetails()
		if target == nil || target.Attributes[terminalDropAttribute] == "" {
			return
		}
		bus.Publish(domain.EventTerminalFilesDropped, domain.TerminalFilesDroppedEvent{
			TerminalID: target.Attributes[terminalDropAttribute],
			Paths:      event.Context().DroppedFiles(),
		})
	})
}
