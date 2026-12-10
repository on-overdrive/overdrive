package app

import (
	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// Attributes the interface sets on the elements files can be dropped on:
// a terminal, or the message box of an agent's chat.
const (
	terminalDropAttribute = "data-terminal-id"
	chatDropAttribute     = "data-chat-terminal-id"
)

// forwardDroppedFiles tells the frontend which terminal or chat files were
// dropped on: the web view alone does not know their paths.
func forwardDroppedFiles(bus *eventbus.Bus, window *application.WebviewWindow) {
	window.OnWindowEvent(events.Common.WindowFilesDropped, func(event *application.WindowEvent) {
		target := event.Context().DropTargetDetails()
		if target == nil {
			return
		}
		paths := event.Context().DroppedFiles()
		if terminalID := target.Attributes[chatDropAttribute]; terminalID != "" {
			bus.Publish(domain.EventChatFilesDropped, domain.TerminalFilesDroppedEvent{TerminalID: terminalID, Paths: paths})
		} else if terminalID := target.Attributes[terminalDropAttribute]; terminalID != "" {
			bus.Publish(domain.EventTerminalFilesDropped, domain.TerminalFilesDroppedEvent{TerminalID: terminalID, Paths: paths})
		}
	})
}
