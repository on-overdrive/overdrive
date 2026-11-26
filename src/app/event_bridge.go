package app

import (
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// forwardEventsToFrontend emits every event of the bus to the frontend under
// the same name.
func forwardEventsToFrontend(bus *eventbus.Bus, instance *application.App) {
	bus.SubscribeAll(func(event eventbus.Event) {
		instance.Event.Emit(event.Name, event.Payload)
	})
}
