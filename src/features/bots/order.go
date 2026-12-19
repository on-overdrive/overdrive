package bots

import (
	"slices"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Move puts a bot at a position among the bots of its kind: pinned bots move
// among the pinned ones, the others among the rest. The position counts from
// zero in the whole list as it shows, and is held to the bots of its kind.
func (service *Service) Move(botID string, position int) error {
	return service.place(botID, func(others []Bot, pinned bool) int { return position })
}

// MoveBefore puts a bot just before another one; with no other bot, at the end
// of its kind. A bot cannot cross from the pinned bots to the others this way:
// it goes to the edge of its own kind.
func (service *Service) MoveBefore(botID string, beforeID string) error {
	return service.place(botID, func(others []Bot, pinned bool) int {
		if position := slices.IndexFunc(others, func(other Bot) bool { return other.ID == beforeID }); position >= 0 && beforeID != "" {
			return position
		}
		return len(others)
	})
}

// SetPinned pins a bot, which then shows first at the end of the pinned ones,
// or unpins it, which puts it at the top of the others.
func (service *Service) SetPinned(botID string, pinned bool) error {
	return service.change(botID, func(bot *Bot) { bot.Pinned = pinned }, func(others []Bot, _ bool) int {
		pinnedOthers := 0
		for _, other := range others {
			if other.Pinned {
				pinnedOthers++
			}
		}
		return pinnedOthers
	})
}

func (service *Service) place(botID string, position func(others []Bot, pinned bool) int) error {
	return service.change(botID, func(*Bot) {}, position)
}

// change applies a change to a bot, puts it where position says among the
// other bots, and numbers the bots again.
func (service *Service) change(botID string, change func(*Bot), position func(others []Bot, pinned bool) int) error {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	bots, err := service.store.list()
	if err != nil {
		return err
	}
	index := slices.IndexFunc(bots, func(bot Bot) bool { return bot.ID == botID })
	if index < 0 {
		return failures.New(failures.KindNotFound, "this bot no longer exists")
	}
	moved := bots[index]
	change(&moved)
	others := slices.Delete(slices.Clone(bots), index, index+1)
	pinnedOthers := 0
	for _, other := range others {
		if other.Pinned {
			pinnedOthers++
		}
	}
	first, last := pinnedOthers, len(others)
	if moved.Pinned {
		first, last = 0, pinnedOthers
	}
	target := min(max(position(others, moved.Pinned), first), last)
	ordered := slices.Insert(others, target, moved)
	for number := range ordered {
		if ordered[number].Order == number+1 && (ordered[number].ID != botID || ordered[number].Pinned == bots[index].Pinned) {
			continue
		}
		ordered[number].Order = number + 1
		if err := service.store.write(ordered[number]); err != nil {
			return err
		}
	}
	return nil
}
