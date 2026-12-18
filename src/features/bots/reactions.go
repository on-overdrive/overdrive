package bots

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Events a bot can react to.
const (
	// EventOverdriveStarted happens once Overdrive opens.
	EventOverdriveStarted = "overdrive-started"
	// EventComputerWoke happens when the computer wakes from sleep.
	EventComputerWoke = "computer-woke"
)

// Events lists the events a bot can react to.
var Events = []string{EventOverdriveStarted, EventComputerWoke}

// eventSentences tell the bot what happened, before its prompt.
var eventSentences = map[string]string{
	EventOverdriveStarted: "Overdrive just opened.",
	EventComputerWoke:     "The computer just woke from sleep.",
}

const (
	// wakeCheckInterval is how often the clock is looked at to notice a sleep.
	wakeCheckInterval = 30 * time.Second
	// sleepThreshold is how much more time than expected must pass between
	// two looks for the computer to have slept.
	sleepThreshold = 2 * time.Minute
	// maximumReactionPrompt bounds the prompt of a reaction.
	maximumReactionPrompt = 8 * 1024
	// restartWindow is how soon after a reaction to Overdrive opening an
	// opening is a restart, such as an update or a development build, which
	// the bot does not react to again.
	restartWindow = time.Hour
)

// Reaction is what a bot does when an event happens: its prompt
// continues the conversation of the last time, or opens one.
type Reaction struct {
	Event  string `json:"event" yaml:"event"`
	Prompt string `json:"prompt" yaml:"prompt"`
}

// Reactions returns the events a bot reacts to, with what it does then.
func (service *Service) Reactions(botID string) ([]Reaction, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	saved, err := service.store.readConfiguration(botID)
	if err != nil {
		return nil, failures.Wrap(failures.KindNotFound, "this bot no longer exists", err)
	}
	if saved.Reactions == nil {
		return []Reaction{}, nil
	}
	return saved.Reactions, nil
}

// SetReaction makes a bot react to an event with the prompt, in place of
// what it did before on it. The bot sets its reactions itself, through the
// command line, never the user.
func SetReaction(service *Service, botID string, event string, prompt string) ([]Reaction, error) {
	prompt = strings.TrimSpace(prompt)
	switch {
	case !slices.Contains(Events, event):
		return nil, failures.New(failures.KindInvalidInput, "unknown event "+event+": choose one of "+strings.Join(Events, ", "))
	case prompt == "":
		return nil, failures.New(failures.KindInvalidInput, "write what the bot should do then")
	case len(prompt) > maximumReactionPrompt:
		return nil, failures.New(failures.KindInvalidInput, "the prompt of a reaction holds at most 8 KiB")
	}
	return service.changeReactions(botID, func(reactions []Reaction) []Reaction {
		reactions = slices.DeleteFunc(reactions, func(reaction Reaction) bool { return reaction.Event == event })
		return append(reactions, Reaction{Event: event, Prompt: prompt})
	})
}

// RemoveReaction stops a bot from reacting to an event.
func RemoveReaction(service *Service, botID string, event string) ([]Reaction, error) {
	return service.changeReactions(botID, func(reactions []Reaction) []Reaction {
		return slices.DeleteFunc(reactions, func(reaction Reaction) bool { return reaction.Event == event })
	})
}

func (service *Service) changeReactions(botID string, change func([]Reaction) []Reaction) ([]Reaction, error) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	saved, err := service.store.readConfiguration(botID)
	if err != nil {
		return nil, failures.Wrap(failures.KindNotFound, "this bot no longer exists", err)
	}
	saved.Reactions = change(slices.Clone(saved.Reactions))
	if err := service.store.writeConfiguration(botID, saved); err != nil {
		return nil, err
	}
	if saved.Reactions == nil {
		return []Reaction{}, nil
	}
	return saved.Reactions, nil
}

// React wakes each bot that reacts to the event, and
// keeps it in their activity. Detail, when given, tells more of the event.
func React(service *Service, event string, detail string) {
	if !service.Enabled() {
		return
	}
	bots, err := service.List()
	if err != nil {
		return
	}
	for _, bot := range bots {
		reactions, err := service.Reactions(bot.ID)
		if err != nil {
			continue
		}
		for _, reaction := range reactions {
			if reaction.Event != event {
				continue
			}
			if event == EventOverdriveStarted {
				if ranAt, ran := service.lastRun(bot.ID, ReactionJob(event)); ran && time.Since(ranAt) < restartWindow {
					continue
				}
			}
			sentence := eventSentences[event]
			if detail != "" {
				sentence += " " + detail
			}
			_, err := StartInBackground(service, bot.ID, ReactionJob(event), sentence+"\n\n"+reaction.Prompt, reaction.Prompt)
			activity := Activity{Kind: ActivityEvent, Action: "reacted to " + event, Detail: reaction.Prompt}
			if err != nil {
				activity.Failed, activity.Error = true, err.Error()
			}
			_ = Record(service, bot.ID, activity)
		}
	}
}

// WatchWake makes the bots react when the computer wakes, until the context
// ends. A sleep shows as a look at the clock that comes much later than
// planned.
func WatchWake(ctx context.Context, service *Service) {
	ticker := time.NewTicker(wakeCheckInterval)
	defer ticker.Stop()
	// The wall clock, stripped of its monotonic reading, counts the sleep.
	last := time.Now().Round(0)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			now := time.Now().Round(0)
			if slept := now.Sub(last) - wakeCheckInterval; slept > sleepThreshold {
				React(service, EventComputerWoke, fmt.Sprintf("It slept for %s.", slept.Round(time.Minute)))
			}
			last = now
		}
	}
}
