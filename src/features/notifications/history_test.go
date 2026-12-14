package notifications

import (
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/database"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

func newTestNotifier(t *testing.T) (*Notifier, *History) {
	t.Helper()
	connection, err := database.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	history := NewHistory(connection)
	return NewNotifier(memorySettings{}, eventbus.New(), history), history
}

func TestTheHistoryKeepsWhatNeedsTheUser(t *testing.T) {
	notifier, history := newTestNotifier(t)

	notifier.announce(domain.TaskStatusChangedEvent{TaskID: "task", Title: "Login", Status: domain.TaskStatusWaitingForInput})
	notifier.announce(domain.TaskStatusChangedEvent{TaskID: "task", Title: "Login", Status: domain.TaskStatusRunning})
	notifier.announceBuildFinished(domain.BuildFinishedEvent{TaskID: "other", Status: "failing", Branch: "main"})

	entries, err := history.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[1].Kind != EntryKindQuestion || entries[0].Kind != EntryKindBuild {
		t.Fatalf("entries = %+v", entries)
	}
	if unread, _ := history.Unread(); unread != 2 {
		t.Fatalf("unread = %d, want 2", unread)
	}

	// Looking at the task reads its notifications only.
	notifier.SetAttention("task", true)
	if unread, _ := history.Unread(); unread != 1 {
		t.Fatalf("unread = %d after looking at the task, want 1", unread)
	}
	if err := notifier.MarkRead(""); err != nil {
		t.Fatal(err)
	}
	if unread, _ := history.Unread(); unread != 0 {
		t.Fatalf("unread = %d after reading all, want 0", unread)
	}
	if err := notifier.ClearHistory(); err != nil {
		t.Fatal(err)
	}
	if entries, _ := history.List(); len(entries) != 0 {
		t.Fatalf("entries = %+v after clearing", entries)
	}
}

// The agents stopped as the application quits raise no notification.
func TestAStoppedNotifierRecordsNothing(t *testing.T) {
	notifier, history := newTestNotifier(t)
	notifier.Stop()

	notifier.announce(domain.TaskStatusChangedEvent{TaskID: "task", Title: "Login", Status: domain.TaskStatusFailed})

	if entries, _ := history.List(); len(entries) != 0 {
		t.Fatalf("entries = %+v", entries)
	}
}

// A kind turned off is neither shown nor kept; the other kinds still are.
func TestAKindTurnedOffIsNotKept(t *testing.T) {
	notifier, history := newTestNotifier(t)
	if err := notifier.SetKindEnabled(EntryKindBuild, false); err != nil {
		t.Fatal(err)
	}

	notifier.announceBuildFinished(domain.BuildFinishedEvent{TaskID: "task", Status: "failing", Branch: "main"})
	notifier.announce(domain.TaskStatusChangedEvent{TaskID: "task", Title: "Login", Status: domain.TaskStatusFailed})

	entries, _ := history.List()
	if len(entries) != 1 || entries[0].Kind != EntryKindFailure {
		t.Fatalf("entries = %+v", entries)
	}
}

// A quality gate that turned says so, rather than a build that finished.
func TestAQualityGateIsNamedAsSuch(t *testing.T) {
	notifier, history := newTestNotifier(t)

	notifier.announceBuildFinished(domain.BuildFinishedEvent{TaskID: "task", Provider: "sonar", Name: "Quality gate", Status: "failing", Branch: "feat/x"})
	notifier.announceBuildFinished(domain.BuildFinishedEvent{TaskID: "task", Provider: "jenkins", Name: "api", Status: "failing", Branch: "feat/x"})

	entries, _ := history.List()
	if len(entries) != 2 || entries[1].Title != "Quality gate failed" || entries[1].Body != "Quality gate · feat/x" || entries[0].Title != "Build failed" {
		t.Fatalf("entries = %+v", entries)
	}
}
