package notifications

import (
	"context"
	"log/slog"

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
// the application until the context ends. It follows the preference of the
// questions: turned off, they leave no badge.
func WatchBadge(ctx context.Context, notifier *Notifier, bus *eventbus.Bus, agents WaitingAgents, badge Badge) {
	for _, name := range []string{domain.EventAgentStatusChanged, domain.EventTaskRemoved} {
		bus.Subscribe(name, func(eventbus.Event) { notifier.refreshBadge() })
	}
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

// refreshBadge has the badge counted again, without waiting for it: showing it
// waits for the main thread.
func (notifier *Notifier) refreshBadge() {
	select {
	case notifier.badgeStale <- struct{}{}:
	default:
	}
}

// badgeCount adds up the agents waiting in the tasks that may notify.
func (notifier *Notifier) badgeCount(waiting map[string]int) int {
	if !notifier.Enabled() || !notifier.kindEnabled(EntryKindQuestion) {
		return 0
	}
	notifier.mutex.Lock()
	silent := notifier.silent
	notifier.mutex.Unlock()
	count := 0
	for taskID, agents := range waiting {
		if silent == nil || !silent(taskID) {
			count += agents
		}
	}
	return count
}
