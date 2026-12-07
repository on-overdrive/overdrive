package notifications

import (
	"context"
	"fmt"
	"sync"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

const (
	enabledSettingKey        = "notifications.enabled"
	notificationTaskData     = "taskId"
	notificationTerminalData = "terminalId"
	notificationPullRequest  = "pullRequestUrl"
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
		taskID, _ := result.Response.UserInfo[notificationTaskData].(string)
		terminalID, _ := result.Response.UserInfo[notificationTerminalData].(string)
		pullRequestURL, _ := result.Response.UserInfo[notificationPullRequest].(string)
		if taskID != "" || terminalID != "" || pullRequestURL != "" {
			notifier.publisher.Publish(domain.EventNotificationOpened, domain.NotificationOpenedEvent{TaskID: taskID, TerminalID: terminalID, PullRequestURL: pullRequestURL})
		}
	})

	notifier.mutex.Lock()
	notifier.native = native
	notifier.mutex.Unlock()

	if notifier.Enabled() {
		// On macOS the first request shows the permission prompt; later calls
		// return the stored answer.
		requestAuthorization(native)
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

// Subscribe listens to task status changes and failed scripts on the bus.
func (notifier *Notifier) Subscribe(bus *eventbus.Bus) {
	bus.Subscribe(domain.EventTaskStatusChanged, func(event eventbus.Event) {
		if change, ok := event.Payload.(domain.TaskStatusChangedEvent); ok {
			notifier.announce(change)
		}
	})
	bus.Subscribe(domain.EventScriptFailed, func(event eventbus.Event) {
		if failure, ok := event.Payload.(domain.ScriptFailedEvent); ok {
			notifier.announceScriptFailure(failure)
		}
	})
	bus.Subscribe(domain.EventSSHAccessRequested, func(event eventbus.Event) {
		if request, ok := event.Payload.(domain.SSHAccessRequestedEvent); ok {
			notifier.announceSSHAccessRequest(request)
		}
	})
	bus.Subscribe(domain.EventBuildFinished, func(event eventbus.Event) {
		if finished, ok := event.Payload.(domain.BuildFinishedEvent); ok {
			notifier.announceBuildFinished(finished)
		}
	})
	bus.Subscribe(domain.EventPullRequestChanged, func(event eventbus.Event) {
		if change, ok := event.Payload.(domain.PullRequestChangedEvent); ok {
			notifier.announcePullRequestChange(change)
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
		requestAuthorization(native)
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

	notifier.sendWithSound(native, momentOf(change.Status), notifications.NotificationOptions{
		ID:    "task-" + change.TaskID,
		Title: change.Title,
		Body:  messageFor(change.Status),
		Data:  map[string]interface{}{notificationTaskData: change.TaskID},
	})
}

// announceScriptFailure notifies a failed script while the window is in the
// background; in front, the window shows the failure itself.
func (notifier *Notifier) announceScriptFailure(failure domain.ScriptFailedEvent) {
	if !notifier.Enabled() {
		return
	}
	notifier.mutex.Lock()
	native := notifier.native
	inFront := notifier.windowFocused
	notifier.mutex.Unlock()
	if native == nil || inFront {
		return
	}
	if allowed, err := native.CheckNotificationAuthorization(); err != nil || !allowed {
		return
	}
	notifier.sendWithSound(native, momentFailure, notifications.NotificationOptions{
		ID:    "script-" + failure.TerminalID,
		Title: failure.Name + " failed",
		Body:  fmt.Sprintf("The script exited with code %d.", failure.ExitCode),
		Data:  map[string]interface{}{notificationTaskData: failure.TaskID, notificationTerminalData: failure.TerminalID},
	})
}

// announceSSHAccessRequest notifies an agent waiting for the user to allow
// an SSH connection while the window is in the background; in front, the
// window asks itself.
func (notifier *Notifier) announceSSHAccessRequest(request domain.SSHAccessRequestedEvent) {
	if !notifier.Enabled() {
		return
	}
	notifier.mutex.Lock()
	native := notifier.native
	inFront := notifier.windowFocused
	notifier.mutex.Unlock()
	if native == nil || inFront {
		return
	}
	if allowed, err := native.CheckNotificationAuthorization(); err != nil || !allowed {
		return
	}
	notifier.sendWithSound(native, momentQuestion, notifications.NotificationOptions{
		ID:    "ssh-" + request.RequestID,
		Title: request.TaskTitle,
		Body:  "Asks to use " + request.ConnectionName + ": " + request.Detail,
		Data:  map[string]interface{}{notificationTaskData: request.TaskID},
	})
}

// announcePullRequestChange notifies a change on a pull request of the
// board, even in front: the board may not be on screen.
func (notifier *Notifier) announcePullRequestChange(change domain.PullRequestChangedEvent) {
	if !notifier.Enabled() {
		return
	}
	notifier.mutex.Lock()
	native := notifier.native
	notifier.mutex.Unlock()
	if native == nil {
		return
	}
	if allowed, err := native.CheckNotificationAuthorization(); err != nil || !allowed {
		return
	}
	send(native, notifications.NotificationOptions{
		ID:    "pull-request-" + change.Key,
		Title: change.Title,
		Body:  change.Body,
		Data:  map[string]interface{}{notificationPullRequest: change.URL},
	})
}

// buildResults says how a build ended, in a notification title.
var buildResults = map[string]string{
	"passing":  "Build passed",
	"failing":  "Build failed",
	"unstable": "Build unstable",
	"aborted":  "Build aborted",
}

// announceBuildFinished notifies a build of a task that ended, unless the
// user looks at the task.
func (notifier *Notifier) announceBuildFinished(finished domain.BuildFinishedEvent) {
	if !notifier.Enabled() {
		return
	}
	notifier.mutex.Lock()
	native := notifier.native
	lookingAtIt := notifier.windowFocused && notifier.viewedTaskID == finished.TaskID
	notifier.mutex.Unlock()
	if native == nil || lookingAtIt {
		return
	}
	if allowed, err := native.CheckNotificationAuthorization(); err != nil || !allowed {
		return
	}
	moment := momentFailure
	if finished.Status == "passing" {
		moment = momentFinished
	}
	body := finished.Branch
	if finished.Name != "" {
		body = finished.Name + " · " + finished.Branch
	}
	notifier.sendWithSound(native, moment, notifications.NotificationOptions{
		ID:    "build-" + finished.TaskID + "-" + finished.Name,
		Title: buildTitle(finished.Status),
		Body:  body,
		Data:  map[string]interface{}{notificationTaskData: finished.TaskID},
	})
}

func buildTitle(status string) string {
	if title, found := buildResults[status]; found {
		return title
	}
	return "Build finished"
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
