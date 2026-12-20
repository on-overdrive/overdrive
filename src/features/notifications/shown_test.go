package notifications

import (
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// recordingRemover notes what is taken back; "*" stands for everything.
type recordingRemover struct {
	mutex   sync.Mutex
	removed []string
}

func (remover *recordingRemover) RemoveDeliveredNotification(identifier string) error {
	remover.mutex.Lock()
	defer remover.mutex.Unlock()
	remover.removed = append(remover.removed, identifier)
	return nil
}

func (remover *recordingRemover) RemoveAllDeliveredNotifications() error {
	remover.mutex.Lock()
	defer remover.mutex.Unlock()
	remover.removed = append(remover.removed, "*")
	return nil
}

func (remover *recordingRemover) expect(t *testing.T, want ...string) {
	t.Helper()
	remover.mutex.Lock()
	defer remover.mutex.Unlock()
	slices.Sort(remover.removed)
	if !slices.Equal(remover.removed, want) {
		t.Fatalf("taken back = %v, want %v", remover.removed, want)
	}
	remover.removed = nil
}

func TestANotificationLeavesOnItsOwnInFront(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		native := &recordingRemover{}
		var shown shownNotifications
		shown.add(native, "behind", "first", 0)
		shown.add(native, "in front", "second", inFrontDelay)
		time.Sleep(inFrontDelay - time.Second)
		// A newer one with the same identifier gets its whole time.
		shown.add(native, "in front", "second", inFrontDelay)
		time.Sleep(2 * time.Second)
		synctest.Wait()
		native.expect(t)
		time.Sleep(inFrontDelay)
		synctest.Wait()
		native.expect(t, "in front")
	})
}

func TestNotificationsAreTakenBackOnceSeen(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		native := &recordingRemover{}
		var shown shownNotifications
		shown.add(native, "task-first", "first", inFrontDelay)
		shown.add(native, "build-first", "first", 0)
		shown.add(native, "task-second", "second", 0)

		shown.remove(native, "task-unknown")
		native.expect(t)
		shown.removeTask(native, "first")
		native.expect(t, "build-first", "task-first")
		shown.remove(native, "task-second")
		native.expect(t, "task-second")

		shown.add(native, "task-first", "first", inFrontDelay)
		shown.removeAll(native)
		time.Sleep(2 * inFrontDelay)
		synctest.Wait()
		native.expect(t, "*")
	})
}
