package notifications

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

type waitingAgents struct {
	mutex   sync.Mutex
	waiting map[string]int
}

func (agents *waitingAgents) WaitingAgents() map[string]int {
	agents.mutex.Lock()
	defer agents.mutex.Unlock()
	return agents.waiting
}

func (agents *waitingAgents) set(waiting map[string]int) {
	agents.mutex.Lock()
	defer agents.mutex.Unlock()
	agents.waiting = waiting
}

// recordingBadge passes on each count shown, after failing as many times as asked.
type recordingBadge struct {
	failures int
	attempts chan int
}

func (badge *recordingBadge) Show(count int) error {
	failed := badge.failures > 0
	badge.failures--
	badge.attempts <- count
	if failed {
		return errors.New("no dock")
	}
	return nil
}

func (badge *recordingBadge) expect(t *testing.T, want int) {
	t.Helper()
	select {
	case count := <-badge.attempts:
		if count != want {
			t.Fatalf("badge = %d, want %d", count, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("the badge did not change, want %d", want)
	}
}

func TestTheBadgeCountsTheAgentsThatAsk(t *testing.T) {
	bus := eventbus.New()
	notifier := NewNotifier(memorySettings{}, bus, nil)
	notifier.SetSilence(func(taskID string) bool { return taskID == "silent bot" })
	service := NewService(notifier, nil)
	// Agents left waiting by a restart show without any event.
	agents := &waitingAgents{waiting: map[string]int{"first": 2, "second": 1, "silent bot": 1}}
	badge := &recordingBadge{failures: 1, attempts: make(chan int)}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go WatchBadge(ctx, notifier, bus, agents, badge)

	badge.expect(t, 3)
	// The first try failed: the next change shows it again.
	bus.Publish(domain.EventAgentStatusChanged, domain.AgentStatusChangedEvent{})
	badge.expect(t, 3)

	agents.set(map[string]int{"second": 1})
	bus.Publish(domain.EventTaskRemoved, domain.TaskRemovedEvent{TaskID: "first"})
	badge.expect(t, 1)

	if err := service.SetKindEnabled(EntryKindQuestion, false); err != nil {
		t.Fatal(err)
	}
	badge.expect(t, 0)
	if err := service.SetKindEnabled(EntryKindQuestion, true); err != nil {
		t.Fatal(err)
	}
	badge.expect(t, 1)
	if err := service.SetEnabled(false); err != nil {
		t.Fatal(err)
	}
	badge.expect(t, 0)
}

func TestLookingAtAQuestionTakesItOffTheBadge(t *testing.T) {
	bus := eventbus.New()
	notifier := NewNotifier(memorySettings{}, bus, nil)
	service := NewService(notifier, nil)
	agents := &waitingAgents{waiting: map[string]int{"first": 1, "second": 1}}
	badge := &recordingBadge{attempts: make(chan int)}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go WatchBadge(ctx, notifier, bus, agents, badge)
	badge.expect(t, 2)
	asks := func(taskID string) {
		bus.Publish(domain.EventAgentStatusChanged, domain.AgentStatusChangedEvent{TaskID: taskID, Status: domain.TaskStatusWaitingForInput})
	}

	// On screen behind another application, the question is not seen yet.
	service.SetAttention("first", false)
	service.SetAttention("first", true)
	badge.expect(t, 1)

	// Asked on screen, it is seen at once; elsewhere, it counts again.
	asks("first")
	service.SetAttention("second", true)
	badge.expect(t, 0)
	asks("first")
	badge.expect(t, 1)
}
