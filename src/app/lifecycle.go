package app

import (
	"context"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// lifecycle starts the background components once Wails runs and stops them
// when it quits. It exposes no method to the frontend.
type lifecycle struct {
	services *services
}

// ServiceStartup is called by Wails when the application starts.
func (component *lifecycle) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	return component.services.start(ctx)
}

// ServiceShutdown is called by Wails when the application quits. On macOS
// the process exits right after, so the deferred shutdown of Run never runs.
func (component *lifecycle) ServiceShutdown() error {
	component.services.shutdown()
	return nil
}

// showWindowWhenNotificationOpens brings the window forward when the user
// clicks the notification of a task; the frontend selects the task.
func showWindowWhenNotificationOpens(bus *eventbus.Bus, window *application.WebviewWindow) {
	bus.Subscribe(domain.EventNotificationOpened, func(eventbus.Event) {
		window.Show()
		window.Focus()
	})
}
