package notifications

import (
	"context"
	"fmt"
	"log/slog"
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
// the user is already looking at it, and keeps every one in the history.
type Notifier struct {
	settings  SettingsStore
	publisher eventbus.Publisher
	history   HistoryStore

	mutex         sync.Mutex
	native        *notifications.NotificationService
	viewedTaskID  string
	windowFocused bool
	stopped       bool
	// soundsDirectory keeps the sounds the user imported.
	soundsDirectory string
	// silent tells the tasks whose change of status must not be announced.
	silent func(taskID string) bool
	// badgeStale asks for the badge to be counted again.
	badgeStale chan struct{}
	// seenQuestions holds the tasks whose questions the user looked at: they
	// leave the badge, until an agent of the task asks again.
	seenQuestions map[string]bool
	// shown follows the notifications the system shows.
	shown shownNotifications
}

// SetSilence names the tasks whose change of status is not announced, such
// as a bot working on its own.
func (notifier *Notifier) SetSilence(silent func(taskID string) bool) {
	notifier.mutex.Lock()
	notifier.silent = silent
	notifier.mutex.Unlock()
}

// NewNotifier returns a notifier; Start connects it to the system. A nil
// history keeps no history.
func NewNotifier(settings SettingsStore, publisher eventbus.Publisher, history HistoryStore) *Notifier {
	return &Notifier{settings: settings, publisher: publisher, history: history, badgeStale: make(chan struct{}, 1), seenQuestions: map[string]bool{}}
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

// Stop releases the native notifications and records no more: the agents
// stopped as the application quits must not raise any.
func (notifier *Notifier) Stop() {
	notifier.mutex.Lock()
	native := notifier.native
	notifier.native = nil
	notifier.stopped = true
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
	bus.Subscribe(domain.EventBotMessage, func(event eventbus.Event) {
		if message, ok := event.Payload.(domain.BotMessageEvent); ok {
			notifier.announceBotMessage(message)
		}
	})
	bus.Subscribe(domain.EventBuildFinished, func(event eventbus.Event) {
		if finished, ok := event.Payload.(domain.BuildFinishedEvent); ok {
			notifier.announceBuildFinished(finished)
		}
	})
	bus.Subscribe(domain.EventAutomergeChanged, func(event eventbus.Event) {
		if change, ok := event.Payload.(domain.AutomergeChangedEvent); ok && change.Merged {
			notifier.announceMerge(change)
		}
	})
	bus.Subscribe(domain.EventUsageAlert, func(event eventbus.Event) {
		if alert, ok := event.Payload.(domain.UsageAlertEvent); ok {
			notifier.announceUsageAlert(alert)
		}
	})
	bus.Subscribe(domain.EventBudgetReached, func(event eventbus.Event) {
		if reached, ok := event.Payload.(domain.BudgetReachedEvent); ok {
			notifier.announceBudgetReached(reached)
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
	notifier.refreshBadge()
	notifier.mutex.Lock()
	native := notifier.native
	notifier.mutex.Unlock()
	if enabled && native != nil {
		requestAuthorization(native)
	}
	return nil
}

// SetAttention records which task the user looks at and whether the window
// has the focus. The notifications of the task on screen are read, and those
// the system shows leave: all of them when the window comes to the front, then
// those of each task the user opens.
func (notifier *Notifier) SetAttention(viewedTaskID string, windowFocused bool) {
	notifier.mutex.Lock()
	cameToFront := windowFocused && !notifier.windowFocused
	notifier.viewedTaskID = viewedTaskID
	notifier.windowFocused = windowFocused
	if windowFocused && viewedTaskID != "" {
		notifier.seenQuestions[viewedTaskID] = true
	}
	native := notifier.native
	notifier.mutex.Unlock()
	notifier.refreshBadge()
	if native != nil && cameToFront {
		notifier.shown.removeAll(native)
	} else if native != nil && windowFocused && viewedTaskID != "" {
		notifier.shown.removeTask(native, viewedTaskID)
	}
	if notifier.history == nil || !windowFocused || viewedTaskID == "" {
		return
	}
	if changed, err := notifier.history.MarkTaskRead(viewedTaskID); err == nil && changed {
		notifier.publishHistoryChanged()
	}
}

// History returns the notifications kept, newest first.
func (notifier *Notifier) History() ([]Entry, error) {
	if notifier.history == nil {
		return []Entry{}, nil
	}
	return notifier.history.List()
}

// MarkRead marks one notification read, or every one for an empty
// identifier.
func (notifier *Notifier) MarkRead(id string) error {
	if notifier.history == nil {
		return nil
	}
	var err error
	if id == "" {
		err = notifier.history.MarkAllRead()
	} else {
		err = notifier.history.MarkRead(id)
	}
	if err != nil {
		return err
	}
	notifier.publishHistoryChanged()
	return nil
}

// ClearHistory forgets every notification.
func (notifier *Notifier) ClearHistory() error {
	if notifier.history == nil {
		return nil
	}
	if err := notifier.history.Clear(); err != nil {
		return err
	}
	notifier.publishHistoryChanged()
	return nil
}

func (notifier *Notifier) announce(change domain.TaskStatusChangedEvent) {
	if !change.Status.NeedsAttention() {
		// Answered, or back at work: what was said no longer holds.
		if native := notifier.connection(); native != nil {
			notifier.shown.remove(native, taskNotificationID(change.TaskID))
		}
		return
	}
	notifier.mutex.Lock()
	silent := notifier.silent
	notifier.mutex.Unlock()
	if silent != nil && silent(change.TaskID) {
		return
	}
	if !notifier.kindEnabled(entryKindOf(change.Status)) {
		return
	}
	native, lookingAtIt, ok := notifier.prepare(change.TaskID)
	if !ok {
		return
	}
	notifier.record(Entry{
		Kind: entryKindOf(change.Status), Title: change.Title, Body: messageFor(change.Status),
		TaskID: change.TaskID, Read: lookingAtIt,
	})
	if native == nil || lookingAtIt {
		return
	}
	notifier.sendWithSound(native, momentOf(change.Status), notifications.NotificationOptions{
		ID:    taskNotificationID(change.TaskID),
		Title: change.Title,
		Body:  messageFor(change.Status),
		Data:  map[string]interface{}{notificationTaskData: change.TaskID},
	})
}

// taskNotificationID names the notification of the status of a task.
func taskNotificationID(taskID string) string { return "task-" + taskID }

// prepare returns the native notifications when the system may show one,
// and whether the user looks at the task in the window in front. It reports
// false once the notifier stopped.
func (notifier *Notifier) prepare(taskID string) (*notifications.NotificationService, bool, bool) {
	notifier.mutex.Lock()
	native := notifier.native
	stopped := notifier.stopped
	lookingAtIt := notifier.windowFocused && taskID != "" && notifier.viewedTaskID == taskID
	notifier.mutex.Unlock()
	if stopped {
		return nil, false, false
	}
	if native != nil && !notifier.Enabled() {
		native = nil
	}
	if native != nil {
		if allowed, err := native.CheckNotificationAuthorization(); err != nil || !allowed {
			native = nil
		}
	}
	return native, lookingAtIt, true
}

// inFront reports whether the window has the focus.
func (notifier *Notifier) inFront() bool {
	notifier.mutex.Lock()
	defer notifier.mutex.Unlock()
	return notifier.windowFocused
}

// record keeps an entry in the history and tells the interface.
func (notifier *Notifier) record(entry Entry) {
	if notifier.history == nil {
		return
	}
	if _, err := notifier.history.Add(entry); err != nil {
		slog.Warn("recording a notification", "error", err)
		return
	}
	notifier.publishHistoryChanged()
}

func (notifier *Notifier) publishHistoryChanged() {
	unread, err := notifier.history.Unread()
	if err != nil {
		return
	}
	notifier.publisher.Publish(domain.EventNotificationsChanged, domain.NotificationsChangedEvent{Unread: unread})
}

// announceScriptFailure notifies a failed script while the window is in the
// background; in front, the window shows the failure itself.
func (notifier *Notifier) announceScriptFailure(failure domain.ScriptFailedEvent) {
	if !notifier.kindEnabled(EntryKindScript) {
		return
	}
	native, _, ok := notifier.prepare("")
	if !ok {
		return
	}
	title := failure.Name + " failed"
	body := fmt.Sprintf("The script exited with code %d.", failure.ExitCode)
	inFront := notifier.inFront()
	notifier.record(Entry{
		Kind: EntryKindScript, Title: title, Body: body,
		TaskID: failure.TaskID, TerminalID: failure.TerminalID, Read: inFront,
	})
	if native == nil || inFront {
		return
	}
	notifier.sendWithSound(native, momentScript, notifications.NotificationOptions{
		ID:    "script-" + failure.TerminalID,
		Title: title,
		Body:  body,
		Data:  map[string]interface{}{notificationTaskData: failure.TaskID, notificationTerminalData: failure.TerminalID},
	})
}

// announceSSHAccessRequest notifies an agent waiting for the user to allow
// an SSH connection while the window is in the background; in front, the
// window asks itself.
func (notifier *Notifier) announceSSHAccessRequest(request domain.SSHAccessRequestedEvent) {
	if !notifier.kindEnabled(EntryKindSSH) {
		return
	}
	native, _, ok := notifier.prepare("")
	if !ok {
		return
	}
	body := "Asks to use " + request.ConnectionName + ": " + request.Detail
	inFront := notifier.inFront()
	notifier.record(Entry{Kind: EntryKindSSH, Title: request.TaskTitle, Body: body, TaskID: request.TaskID, Read: inFront})
	if native == nil || inFront {
		return
	}
	notifier.sendWithSound(native, momentSSH, notifications.NotificationOptions{
		ID:    "ssh-" + request.RequestID,
		Title: request.TaskTitle,
		Body:  body,
		Data:  map[string]interface{}{notificationTaskData: request.TaskID},
	})
}

// announcePullRequestChange notifies a change on a pull request of the
// board, even in front: the board may not be on screen.
func (notifier *Notifier) announcePullRequestChange(change domain.PullRequestChangedEvent) {
	if !notifier.kindEnabled(EntryKindPullRequest) {
		return
	}
	native, _, ok := notifier.prepare("")
	if !ok {
		return
	}
	notifier.record(Entry{Kind: EntryKindPullRequest, Title: change.Title, Body: change.Body, PullRequestURL: change.URL})
	if native == nil {
		return
	}
	notifier.sendWithSound(native, momentPullRequest, notifications.NotificationOptions{
		ID:    "pull-request-" + change.Key,
		Title: change.Title,
		Body:  change.Body,
		Data:  map[string]interface{}{notificationPullRequest: change.URL},
	})
}

// announceMerge notifies a pull request merged automatically, even in front:
// the task may not be on screen.
func (notifier *Notifier) announceMerge(change domain.AutomergeChangedEvent) {
	if !notifier.kindEnabled(EntryKindMerged) {
		return
	}
	native, lookingAtIt, ok := notifier.prepare(change.TaskID)
	if !ok {
		return
	}
	const body = "The pull request was merged automatically"
	notifier.record(Entry{Kind: EntryKindMerged, Title: change.Title, Body: body, TaskID: change.TaskID, Read: lookingAtIt})
	if native == nil {
		return
	}
	notifier.sendWithSound(native, momentMerged, notifications.NotificationOptions{
		ID:    "merge-" + change.TaskID,
		Title: change.Title,
		Body:  body,
		Data:  map[string]interface{}{notificationTaskData: change.TaskID},
	})
}

// sonarProvider names the quality gates of Sonar among the builds.
const sonarProvider = "sonar"

// buildResults says how a build ended, in a notification title.
var buildResults = map[string]string{
	"passing":  "Build passed",
	"failing":  "Build failed",
	"unstable": "Build unstable",
	"aborted":  "Build aborted",
}

// gateResults says how a quality gate turned, in a notification title.
var gateResults = map[string]string{
	"passing":  "Quality gate passed",
	"failing":  "Quality gate failed",
	"unstable": "Quality gate passed with warnings",
}

// announceBuildFinished notifies a build of a task that ended, unless the
// user looks at the task.
func (notifier *Notifier) announceBuildFinished(finished domain.BuildFinishedEvent) {
	if !notifier.kindEnabled(EntryKindBuild) {
		return
	}
	native, lookingAtIt, ok := notifier.prepare(finished.TaskID)
	if !ok {
		return
	}
	moment := momentBuildFailed
	if finished.Status == "passing" {
		moment = momentBuildPassed
	}
	body := finished.Branch
	if finished.Name != "" {
		body = finished.Name + " · " + finished.Branch
	}
	title := buildTitle(finished.Provider, finished.Status)
	notifier.record(Entry{Kind: EntryKindBuild, Title: title, Body: body, TaskID: finished.TaskID, Read: lookingAtIt})
	if native == nil || lookingAtIt {
		return
	}
	notifier.sendWithSound(native, moment, notifications.NotificationOptions{
		ID:    "build-" + finished.TaskID + "-" + finished.Name,
		Title: title,
		Body:  body,
		Data:  map[string]interface{}{notificationTaskData: finished.TaskID},
	})
}

func buildTitle(provider string, status string) string {
	if title, found := gateResults[status]; found && provider == sonarProvider {
		return title
	}
	if title, found := buildResults[status]; found {
		return title
	}
	return "Build finished"
}

func entryKindOf(status domain.TaskStatus) string {
	switch status {
	case domain.TaskStatusWaitingForInput:
		return EntryKindQuestion
	case domain.TaskStatusFailed:
		return EntryKindFailure
	default:
		return EntryKindFinished
	}
}

func messageFor(status domain.TaskStatus) string {
	switch status {
	case domain.TaskStatusWaitingForInput:
		return "The agent is waiting for you"
	case domain.TaskStatusCompleted:
		return "The agent finished its turn"
	case domain.TaskStatusFailed:
		return "The agent stopped with an error"
	default:
		return ""
	}
}

// announceBotMessage shows what a bot tells the user.
func (notifier *Notifier) announceBotMessage(message domain.BotMessageEvent) {
	if !notifier.kindEnabled(EntryKindFinished) {
		return
	}
	native, lookingAtIt, ok := notifier.prepare(message.TaskID)
	if !ok {
		return
	}
	notifier.record(Entry{Kind: EntryKindFinished, Title: message.Name, Body: message.Message, TaskID: message.TaskID, Read: lookingAtIt})
	if native == nil || lookingAtIt {
		return
	}
	notifier.sendWithSound(native, momentOf(domain.TaskStatusCompleted), notifications.NotificationOptions{
		ID:    "bot-" + message.BotID,
		Title: message.Name,
		Body:  message.Message,
		Data:  map[string]interface{}{notificationTaskData: message.TaskID},
	})
}
