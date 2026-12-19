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
	// breakdownVersion marks a history that counts the projects, the
	// conversations, the tools and the cache rebuilds; an older one reads every
	// transcript again.
	breakdownVersion = 2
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
	// Projects, Conversations and Tools tell where the tokens of each day
	// went; they start later than Days, with the transcripts left then.
	Projects      []DayShare `json:"projects"`
	Conversations []DayShare `json:"conversations"`
	Tools         []DayShare `json:"tools"`
	// CacheRebuilds tells, by cause, the tokens sent again at the full price
	// though the prompt cache had held them, and what they cost more.
	CacheRebuilds []DayShare `json:"cacheRebuilds"`
	// Labels tells what each conversation was about, by its identifier.
	Labels map[string]ConversationLabel `json:"labels"`
	// Tasks tells what the tasks of the conversations were, by identifier.
	Tasks map[string]TaskLabel `json:"tasks"`
	// ReadAt is when the transcripts were last read.
	ReadAt time.Time `json:"readAt"`
}

// dailyHistory is the token history as the settings keep it.
type dailyHistory struct {
	Days             []DayUsage                   `json:"days"`
	Projects         []DayShare                   `json:"projects"`
	Conversations    []DayShare                   `json:"conversations"`
	Tools            []DayShare                   `json:"tools"`
	CacheRebuilds    []DayShare                   `json:"cacheRebuilds"`
	Labels           map[string]ConversationLabel `json:"labels"`
	BreakdownVersion int                          `json:"breakdownVersion"`
	ReadAt           time.Time                    `json:"readAt"`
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
		since := startOfDay(history.ReadAt)
		if history.BreakdownVersion < breakdownVersion {
			since = time.Time{}
		}
		reading := tracker.transcripts.readTranscripts(tracker.projectsDirectory, since)
		history.Days = mergeDays(history.Days, daysOf(reading.answers))
		read := breakdownOf(reading)
		history.Projects = mergeShares(history.Projects, read.projects)
		history.Conversations = mergeShares(history.Conversations, read.conversations)
		history.Tools = mergeShares(history.Tools, read.tools)
		history.CacheRebuilds = mergeShares(history.CacheRebuilds, rebuildShares(reading.rebuilds))
		history.Labels = mergeLabels(history.Labels, read.labels)
		history.BreakdownVersion = breakdownVersion
		history.ReadAt = now
		if tracker.settings != nil {
			if encoded, err := json.Marshal(history); err == nil {
				_ = tracker.settings.Set(dailySettingKey, string(encoded))
			}
		}
	}
	return TokenHistory{
		Days:          history.Days,
		Projects:      history.Projects,
		Conversations: history.Conversations,
		Tools:         history.Tools,
		CacheRebuilds: history.CacheRebuilds,
		Labels:        history.Labels,
		ReadAt:        history.ReadAt,
	}
}

// ConversationsByDay counts the conversations of Claude Code that went on each
// day, from the history kept so far.
func (tracker *Tracker) ConversationsByDay() map[string]int {
	tracker.dailyMutex.Lock()
	defer tracker.dailyMutex.Unlock()
	counts := map[string]int{}
	for _, conversation := range loadDailyHistory(tracker.settings).Conversations {
		counts[conversation.Day]++
	}
	return counts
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
	history := emptyDailyHistory()
	if settings == nil {
		return history
	}
	value, found, err := settings.Get(dailySettingKey)
	if err != nil || !found {
		return history
	}
	if json.Unmarshal([]byte(value), &history) != nil || history.Days == nil {
		return emptyDailyHistory()
	}
	// A history kept before the breakdown lacks its lists.
	if history.Projects == nil || history.Conversations == nil || history.Tools == nil || history.Labels == nil {
		empty := emptyDailyHistory()
		history.Projects, history.Conversations, history.Tools, history.Labels = empty.Projects, empty.Conversations, empty.Tools, empty.Labels
		history.BreakdownVersion = 0
	}
	return history
}

func emptyDailyHistory() dailyHistory {
	return dailyHistory{
		Days:          []DayUsage{},
		Projects:      []DayShare{},
		Conversations: []DayShare{},
		Tools:         []DayShare{},
		CacheRebuilds: []DayShare{},
		Labels:        map[string]ConversationLabel{},
	}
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
