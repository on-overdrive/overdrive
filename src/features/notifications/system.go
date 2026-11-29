package notifications

import (
	"log/slog"
	"os/exec"
	"runtime"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/process"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

const testNotificationID = "test"

// systemSettingsCommands open the notification settings of the systems that
// have such a page.
var systemSettingsCommands = map[string][]string{
	"darwin":  {"open", "x-apple.systempreferences:com.apple.Notifications-Settings.extension"},
	"windows": {"rundll32", "url.dll,FileProtocolHandler", "ms-settings:notifications"},
}

// SystemState is what the system lets the application do.
type SystemState struct {
	// Allowed is false when the system blocks the notifications or has none.
	Allowed bool `json:"allowed"`
	// HasSettings tells whether its notification settings can be opened.
	HasSettings bool `json:"hasSettings"`
}

// SystemState reports whether a notification would reach the user.
func (notifier *Notifier) SystemState() SystemState {
	_, hasSettings := systemSettingsCommands[runtime.GOOS]
	state := SystemState{HasSettings: hasSettings}
	if native := notifier.connection(); native != nil {
		allowed, err := native.CheckNotificationAuthorization()
		state.Allowed = err == nil && allowed
	}
	return state
}

// SendTest shows a notification whatever the user looks at, so they can
// check that the system lets it through.
func (notifier *Notifier) SendTest() error {
	if !notifier.SystemState().Allowed {
		return failures.New(failures.KindConflict, "the system blocks the notifications of overdrive")
	}
	return notifier.connection().SendNotification(notifications.NotificationOptions{
		ID:    testNotificationID,
		Title: "overdrive",
		Body:  "Notifications work.",
	})
}

// OpenSystemSettings opens the notification settings of the system.
func (notifier *Notifier) OpenSystemSettings() error {
	arguments, found := systemSettingsCommands[runtime.GOOS]
	if !found {
		return failures.New(failures.KindNotFound, "this system has no notification settings to open")
	}
	command := exec.Command(arguments[0], arguments[1:]...)
	process.HideConsoleWindow(command)
	return command.Run()
}

func (notifier *Notifier) connection() *notifications.NotificationService {
	notifier.mutex.Lock()
	defer notifier.mutex.Unlock()
	return notifier.native
}

// requestAuthorization asks the user once; the system then remembers the
// answer.
func requestAuthorization(native *notifications.NotificationService) {
	if _, err := native.RequestNotificationAuthorization(); err != nil {
		slog.Warn("asking for the notification permission", "error", err)
	}
}

// send shows a notification, logging why it could not.
func send(native *notifications.NotificationService, options notifications.NotificationOptions) {
	if err := native.SendNotification(options); err != nil {
		slog.Warn("sending a notification", "error", err)
	}
}
