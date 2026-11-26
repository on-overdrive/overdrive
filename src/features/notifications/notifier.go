package notifications

import (
	"context"
	"sync"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

const (
	enabledSettingKey    = "notifications.enabled"
	notificationTaskData = "taskId"
)

// Notifier shows a native notification when a task needs attention, unless
// the user is already looking at it.
type Notifier struct {
	settings  SettingsStore
	publisher eventbus.Publisher

	mutex         sync.Mutex
	native        *notifications.NotificationService
	viewedTaskID  string
	windowFocused bool
}

// NewNotifier returns a notifier; Start connects it to the system.
func NewNotifier(settings SettingsStore, publisher eventbus.Publisher) *Notifier {
	return &Notifier{settings: settings, publisher: publisher}
}

// Start initialises the native notifications. It is started by hand rather
// than registered with Wails: a failing notification service, for example in
// a build without a bundle identifier, must not stop the application.
func (notifier *Notifier) Start(ctx context.Context) error {
	native := notifications.New()
	if err := native.ServiceStartup(ctx, application.ServiceOptions{}); err != nil {
		return err
	}
	native.OnNotificationResponse(func(result notifications.NotificationResult) {
		if result.Error != nil {
			return
		}
		if taskID, ok := result.Response.UserInfo[notificationTaskData].(string); ok && taskID != "" {
			notifier.publisher.Publish(domain.EventNotificationOpened, domain.NotificationOpenedEvent{TaskID: taskID})
		}
	})

	notifier.mutex.Lock()
	notifier.native = native
	notifier.mutex.Unlock()

	if notifier.Enabled() {
		// On macOS the first request shows the permission prompt; later calls
		// return the stored answer.
		_, _ = native.RequestNotificationAuthorization()
	}
	return nil
}

// Stop releases the native notifications.
func (notifier *Notifier) Stop() {
	notifier.mutex.Lock()
	native := notifier.native
	notifier.mutex.Unlock()
	if native != nil {
		_ = native.ServiceShutdown()
	}
}

// Subscribe listens to task status changes on the bus.
func (notifier *Notifier) Subscribe(bus *eventbus.Bus) {
	bus.Subscribe(domain.EventTaskStatusChanged, func(event eventbus.Event) {
		if change, ok := event.Payload.(domain.TaskStatusChangedEvent); ok {
			notifier.announce(change)
		}
	})
}

// Enabled reports whether notifications are on; they are by default.
func (notifier *Notifier) Enabled() bool {
	value, found, err := notifier.settings.Get(enabledSettingKey)
	return err != nil || !found || value != "false"
}

// SetEnabled turns notifications on or off.
func (notifier *Notifier) SetEnabled(enabled bool) error {
	value := "false"
	if enabled {
		value = "true"
	}
	if err := notifier.settings.Set(enabledSettingKey, value); err != nil {
		return err
	}
	notifier.mutex.Lock()
	native := notifier.native
	notifier.mutex.Unlock()
	if enabled && native != nil {
		_, _ = native.RequestNotificationAuthorization()
	}
	return nil
}

// SetAttention records which task the user looks at and whether the window
// has the focus.
func (notifier *Notifier) SetAttention(viewedTaskID string, windowFocused bool) {
	notifier.mutex.Lock()
	defer notifier.mutex.Unlock()
	notifier.viewedTaskID = viewedTaskID
	notifier.windowFocused = windowFocused
}

func (notifier *Notifier) announce(change domain.TaskStatusChangedEvent) {
	if !change.Status.NeedsAttention() || !notifier.Enabled() {
		return
	}
	notifier.mutex.Lock()
	native := notifier.native
	lookingAtIt := notifier.windowFocused && notifier.viewedTaskID == change.TaskID
	notifier.mutex.Unlock()
	if native == nil || lookingAtIt {
		return
	}
	if allowed, err := native.CheckNotificationAuthorization(); err != nil || !allowed {
		return
	}

	_ = native.SendNotification(notifications.NotificationOptions{
		ID:    "task-" + change.TaskID,
		Title: change.Title,
		Body:  messageFor(change.Status),
		Data:  map[string]interface{}{notificationTaskData: change.TaskID},
	})
}

func messageFor(status domain.TaskStatus) string {
	switch status {
	case domain.TaskStatusWaitingForInput:
		return "The agent is waiting for you."
	case domain.TaskStatusCompleted:
		return "The agent finished its turn."
	case domain.TaskStatusFailed:
		return "The agent stopped with an error."
	default:
		return ""
	}
}
