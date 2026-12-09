package usage

import (
	"context"
	"encoding/json"
	"sort"
	"time"
)

const (
	dailySettingKey = "usage.daily"
	// dailyRefreshInterval spaces the readings of the transcripts in the
	// background, well within the month Claude Code keeps them by default.
	dailyRefreshInterval = 3 * time.Hour
	dayLayout            = "2006-01-02"
)

// DayUsage counts the tokens Claude Code used on one day with one model.
type DayUsage struct {
	// Day is the local date, as 2006-01-02.
	Day    string `json:"day"`
	Model  string `json:"model"`
	Tokens Tokens `json:"tokens"`
}

// TokenHistory is every day Claude Code used tokens on this computer, from
// the first time Overdrive read its transcripts.
type TokenHistory struct {
	Days []DayUsage `json:"days"`
	// ReadAt is when the transcripts were last read.
	ReadAt time.Time `json:"readAt"`
}

// dailyHistory is the token history as the settings keep it.
type dailyHistory struct {
	Days   []DayUsage `json:"days"`
	ReadAt time.Time  `json:"readAt"`
}

// RefreshTokenHistory reads the transcripts changed since the day of the last
// reading and returns the history of every day. The days are kept in the
// settings, so they outlive the transcripts Claude Code deletes.
func (tracker *Tracker) RefreshTokenHistory() TokenHistory {
	tracker.dailyMutex.Lock()
	defer tracker.dailyMutex.Unlock()
	history := loadDailyHistory(tracker.settings)
	if tracker.projectsDirectory != "" {
		now := tracker.now()
		// The day of the last reading is read again whole: its answers may
		// have come after, in transcripts changed since.
		answers := readAnswers(tracker.projectsDirectory, startOfDay(history.ReadAt))
		history.Days = mergeDays(history.Days, daysOf(answers))
		history.ReadAt = now
		if tracker.settings != nil {
			if encoded, err := json.Marshal(history); err == nil {
				_ = tracker.settings.Set(dailySettingKey, string(encoded))
			}
		}
	}
	return TokenHistory(history)
}

// WatchTokenHistory reads the transcripts now and then until the context ends,
// so the history keeps the days of transcripts deleted before anyone looks.
func WatchTokenHistory(ctx context.Context, tracker *Tracker) {
	tracker.RefreshTokenHistory()
	ticker := time.NewTicker(dailyRefreshInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			tracker.RefreshTokenHistory()
		}
	}
}

func loadDailyHistory(settings SettingsStore) dailyHistory {
	history := dailyHistory{Days: []DayUsage{}}
	if settings == nil {
		return history
	}
	value, found, err := settings.Get(dailySettingKey)
	if err != nil || !found {
		return history
	}
	if json.Unmarshal([]byte(value), &history) != nil || history.Days == nil {
		return dailyHistory{Days: []DayUsage{}}
	}
	return history
}

// startOfDay is the local midnight before a moment; the zero time stays zero,
// so a first reading takes every transcript.
func startOfDay(moment time.Time) time.Time {
	if moment.IsZero() {
		return moment
	}
	local := moment.Local()
	return time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.Local)
}

// daysOf adds up the answers by local day and model.
func daysOf(answers []answer) []DayUsage {
	byKey := map[string]*DayUsage{}
	keys := []string{}
	for _, each := range answers {
		day := each.at.Local().Format(dayLayout)
		key := day + "\x00" + each.model
		usage, found := byKey[key]
		if !found {
			usage = &DayUsage{Day: day, Model: each.model}
			byKey[key] = usage
			keys = append(keys, key)
		}
		tokens := &usage.Tokens
		tokens.Input += each.usage.Input
		tokens.Output += each.usage.Output
		tokens.CacheCreation += each.usage.CacheCreation
		tokens.CacheRead += each.usage.CacheRead
		count := each.usage.Input + each.usage.Output + each.usage.CacheCreation + each.usage.CacheRead
		tokens.Total += count
		if each.priced {
			tokens.APICost += each.cost
		} else {
			tokens.UnpricedTokens += count
		}
	}
	days := make([]DayUsage, 0, len(keys))
	for _, key := range keys {
		days = append(days, *byKey[key])
	}
	return days
}

// mergeDays keeps, for each day and model, the larger count: a day read
// again counts the same answers or more, unless Claude Code deleted some of
// its transcripts since.
func mergeDays(known []DayUsage, read []DayUsage) []DayUsage {
	index := map[string]int{}
	merged := append([]DayUsage{}, known...)
	for position, usage := range merged {
		index[usage.Day+"\x00"+usage.Model] = position
	}
	for _, usage := range read {
		key := usage.Day + "\x00" + usage.Model
		if position, found := index[key]; found {
			if usage.Tokens.Total > merged[position].Tokens.Total {
				merged[position] = usage
			}
			continue
		}
		index[key] = len(merged)
		merged = append(merged, usage)
	}
	sort.Slice(merged, func(first int, second int) bool {
		if merged[first].Day != merged[second].Day {
			return merged[first].Day < merged[second].Day
		}
		return merged[first].Model < merged[second].Model
	})
	return merged
}
