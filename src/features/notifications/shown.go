package notifications

import (
	"log/slog"
	"sync"
	"time"
)

// inFrontDelay is how long a notification stays while the window is in front:
// enough to read it, as the history of the window keeps it.
const inFrontDelay = 5 * time.Second

// nativeRemover takes back the notifications the system shows.
type nativeRemover interface {
	RemoveDeliveredNotification(identifier string) error
	RemoveAllDeliveredNotifications() error
}

// shownNotification is one the system may still show.
type shownNotification struct {
	taskID string
	// expiry takes it back on its own; nil while the window is behind.
	expiry *time.Timer
}

// shownNotifications follows what the system shows, to take it back once the
// user no longer needs it. The zero value is ready.
type shownNotifications struct {
	mutex sync.Mutex
	byID  map[string]*shownNotification
}

// add follows a notification, which replaces the one with its identifier. A
// positive lifetime takes it back after that time.
func (shown *shownNotifications) add(native nativeRemover, id string, taskID string, lifetime time.Duration) {
	shown.mutex.Lock()
	defer shown.mutex.Unlock()
	if shown.byID == nil {
		shown.byID = map[string]*shownNotification{}
	}
	if replaced := shown.byID[id]; replaced != nil {
		replaced.stopExpiry()
	}
	notification := &shownNotification{taskID: taskID}
	shown.byID[id] = notification
	if lifetime > 0 {
		notification.expiry = time.AfterFunc(lifetime, func() { shown.expire(native, id, notification) })
	}
}

// expire takes back a notification unless another one replaced it.
func (shown *shownNotifications) expire(native nativeRemover, id string, notification *shownNotification) {
	shown.mutex.Lock()
	current := shown.byID[id] == notification
	if current {
		delete(shown.byID, id)
	}
	shown.mutex.Unlock()
	if current {
		logRemoval(native.RemoveDeliveredNotification(id))
	}
}

// remove takes back one notification, if it is shown.
func (shown *shownNotifications) remove(native nativeRemover, id string) {
	shown.mutex.Lock()
	notification := shown.byID[id]
	if notification != nil {
		notification.stopExpiry()
		delete(shown.byID, id)
	}
	shown.mutex.Unlock()
	if notification != nil {
		logRemoval(native.RemoveDeliveredNotification(id))
	}
}

// removeTask takes back the notifications of a task.
func (shown *shownNotifications) removeTask(native nativeRemover, taskID string) {
	shown.mutex.Lock()
	var ids []string
	for id, notification := range shown.byID {
		if notification.taskID == taskID {
			ids = append(ids, id)
		}
	}
	shown.mutex.Unlock()
	for _, id := range ids {
		shown.remove(native, id)
	}
}

// removeAll takes back every notification, those of an earlier run included.
func (shown *shownNotifications) removeAll(native nativeRemover) {
	shown.mutex.Lock()
	for _, notification := range shown.byID {
		notification.stopExpiry()
	}
	shown.byID = nil
	shown.mutex.Unlock()
	logRemoval(native.RemoveAllDeliveredNotifications())
}

func (notification *shownNotification) stopExpiry() {
	if notification.expiry != nil {
		notification.expiry.Stop()
	}
}

func logRemoval(err error) {
	if err != nil {
		slog.Warn("taking back a notification", "error", err)
	}
}
