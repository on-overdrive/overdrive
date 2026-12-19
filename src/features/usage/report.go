package usage

import (
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Windows of the Claude plan.
const (
	WindowFiveHour = "fiveHour"
	WindowSevenDay = "sevenDay"
)

var windowDurations = map[string]time.Duration{
	WindowFiveHour: 5 * time.Hour,
	WindowSevenDay: 7 * 24 * time.Hour,
}

// WindowPoint is the share of a window used at a moment.
type WindowPoint struct {
	At         time.Time `json:"at"`
	Percentage float64   `json:"percentage"`
}

// WindowReport tells where a plan window stands and where it is heading.
type WindowReport struct {
	Window         string        `json:"window"`
	UsedPercentage float64       `json:"usedPercentage"`
	StartsAt       time.Time     `json:"startsAt"`
	ResetsAt       time.Time     `json:"resetsAt"`
	Points         []WindowPoint `json:"points"`
	// Projection is nil when the history cannot tell a pace.
	Projection *Projection `json:"projection"`
	Tokens     Tokens      `json:"tokens"`
	// Consumers are the conversations that used the most of the window
	// lately, the largest first; empty when the transcripts cannot tell.
	Consumers []Consumer `json:"consumers"`
}

// Report returns where a window stands: its samples since it started, the
// projection of its pace, and the tokens Claude Code used in it.
func (tracker *Tracker) Report(window string) (WindowReport, error) {
	duration, known := windowDurations[window]
	if !known {
		return WindowReport{}, failures.New(failures.KindInvalidInput, "unknown usage window "+window)
	}
	tracker.mutex.RLock()
	current := tracker.account.FiveHour
	if window == WindowSevenDay {
		current = tracker.account.SevenDay
	}
	samples := append([]Sample(nil), tracker.history...)
	tracker.mutex.RUnlock()

	now := tracker.now()
	if current == nil || !current.ResetsAt.After(now) {
		return WindowReport{}, failures.New(failures.KindNotFound, "Claude Code has not reported this limit yet")
	}
	startsAt := current.ResetsAt.Add(-duration)
	report := WindowReport{
		Window:         window,
		UsedPercentage: current.UsedPercentage,
		StartsAt:       startsAt,
		ResetsAt:       current.ResetsAt,
		Points:         []WindowPoint{},
		Consumers:      []Consumer{},
	}
	// The recent history teaches the usual pace; the window shows its own.
	learnsFrom := now.Add(-learningSpan)
	readings := make([]reading, 0, len(samples))
	var latestResetsAt time.Time
	var latestPercentage float64
	for _, sample := range samples {
		if sample.At.Before(learnsFrom) {
			continue
		}
		percentage, resetsAt := sample.FiveHour, sample.FiveHourResetsAt
		if window == WindowSevenDay {
			percentage, resetsAt = sample.SevenDay, sample.SevenDayResetsAt
		}
		// Until the first report of a new window, the sessions still tell the
		// share of the one that ended: it was not used in the new one.
		if !resetsAt.IsZero() && !sample.At.Before(resetsAt) {
			continue
		}
		// Before freshest, a late session recorded what it last read.
		if resetsAt.IsZero() && !latestResetsAt.IsZero() {
			continue
		}
		if !resetsAt.IsZero() {
			if olderReading(resetsAt, percentage, latestResetsAt, latestPercentage) {
				continue
			}
			latestResetsAt, latestPercentage = resetsAt, percentage
		}
		readings = append(readings, reading{at: sample.At, percentage: percentage})
		if !sample.At.Before(startsAt) && !sample.At.After(now) {
			report.Points = append(report.Points, WindowPoint{At: sample.At, Percentage: percentage})
		}
	}
	// One reading of the transcripts gives the tokens of the window and the
	// activity over the history learnt from.
	var activity *localActivity
	if tracker.projectsDirectory != "" {
		since := startsAt
		if len(readings) > 0 && readings[0].at.Before(since) {
			since = readings[0].at
		}
		reading := tracker.transcripts.readTranscripts(tracker.projectsDirectory, since)
		answers := reading.answers
		activity = &localActivity{answers: answers, dollarsPerPercent: dollarsPerPercent(samples, answers, window, since)}
		report.Tokens = tokensSince(answers, startsAt)
		report.Consumers = consumersOf(answers, reading.titles, now.Add(-consumerSpans[window]), now, activity.dollarsPerPercent)
	}
	report.Projection = project(readings, activity, startsAt, current.ResetsAt, now, forecastSettingsOf[window])
	return report, nil
}
