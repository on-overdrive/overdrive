package notifications

import (
	"context"
	"log/slog"
	"maps"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

// WaitingAgents counts the agents that wait for an answer of the user.
type WaitingAgents interface {
	// WaitingAgents returns their number in each task that has some.
	WaitingAgents() map[string]int
}

// Badge is the mark on the icon of the application.
type Badge interface {
	// Show writes a count on the icon; zero removes the mark.
	Show(count int) error
}

// WatchBadge keeps the number of agents waiting for the user on the icon of
// the application until the context ends, but those the user looked at since
// they asked. It follows the preference of the questions: turned off, they
// leave no badge.
func WatchBadge(ctx context.Context, notifier *Notifier, bus *eventbus.Bus, agents WaitingAgents, badge Badge) {
	bus.Subscribe(domain.EventAgentStatusChanged, func(event eventbus.Event) {
		if change, ok := event.Payload.(domain.AgentStatusChangedEvent); ok && change.Status == domain.TaskStatusWaitingForInput {
			notifier.noteQuestion(change.TaskID)
		}
		notifier.refreshBadge()
	})
	bus.Subscribe(domain.EventTaskRemoved, func(event eventbus.Event) {
		if removed, ok := event.Payload.(domain.TaskRemovedEvent); ok {
			notifier.forgetQuestions(removed.TaskID)
		}
		notifier.refreshBadge()
	})
	shown := 0
	for {
		if count := notifier.badgeCount(agents.WaitingAgents()); count != shown {
			if err := badge.Show(count); err != nil {
				// The next change tries again.
				slog.Warn("showing the badge of the application", "error", err)
			} else {
				shown = count
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-notifier.badgeStale:
		}
	}
}

// noteQuestion records that an agent of a task asks something: it is new to
// the user, unless the task is on screen.
func (notifier *Notifier) noteQuestion(taskID string) {
	notifier.mutex.Lock()
	defer notifier.mutex.Unlock()
	if !notifier.windowFocused || notifier.viewedTaskID != taskID {
		delete(notifier.seenQuestions, taskID)
	}
}

// forgetQuestions drops what is known of the questions of a deleted task.
func (notifier *Notifier) forgetQuestions(taskID string) {
	notifier.mutex.Lock()
	defer notifier.mutex.Unlock()
	delete(notifier.seenQuestions, taskID)
}

// refreshBadge has the badge counted again, without waiting for it: showing it
// waits for the main thread.
func (notifier *Notifier) refreshBadge() {
	select {
	case notifier.badgeStale <- struct{}{}:
	default:
	}
}

// badgeCount adds up the agents waiting in the tasks that may notify, but
// those the user looked at.
func (notifier *Notifier) badgeCount(waiting map[string]int) int {
	if !notifier.Enabled() || !notifier.kindEnabled(EntryKindQuestion) {
		return 0
	}
	notifier.mutex.Lock()
	silent := notifier.silent
	seen := maps.Clone(notifier.seenQuestions)
	notifier.mutex.Unlock()
	count := 0
	for taskID, agents := range waiting {
		if !seen[taskID] && (silent == nil || !silent(taskID)) {
			count += agents
		}
	}
	return count
}
