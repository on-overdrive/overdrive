// Package schedules creates tasks at a chosen time, once or repeatedly, and
// gives their agent a prompt. Schedules run only while the application does: a
// run missed while it was closed or the computer asleep happens once, as soon
// as possible.
package schedules

import (
	"slices"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// RecurrenceKind tells how often a schedule runs.
type RecurrenceKind string

// Recurrence kinds.
const (
	RecurrenceKindOnce   RecurrenceKind = "once"
	RecurrenceKindHourly RecurrenceKind = "hourly"
	RecurrenceKindDaily  RecurrenceKind = "daily"
	RecurrenceKindWeekly RecurrenceKind = "weekly"
)

const (
	timeOfDayLayout = "15:04"
	daysPerWeek     = 7
	hoursPerDay     = 24
)

// hourIntervals are the hours an hourly schedule may wait between runs: they
// divide a day, so the runs fall at the same hours every day.
var hourIntervals = []int{1, 2, 3, 4, 6, 8, 12}

// Recurrence tells when a schedule runs, in the local time of the computer.
type Recurrence struct {
	Kind RecurrenceKind `json:"kind"`
	// At is the moment of a schedule running once.
	At *time.Time `json:"at"`
	// TimeOfDay is the "HH:MM" of a daily or weekly schedule, and the first
	// run of the day of an hourly one.
	TimeOfDay string `json:"timeOfDay"`
	// EveryHours is the hours between two runs of an hourly schedule.
	EveryHours int `json:"everyHours,omitempty"`
	// Weekdays are the days of a weekly schedule, Sunday being 0.
	Weekdays []int `json:"weekdays"`
}

// Next returns the first run strictly after the moment, in its time zone, and
// false when there is none.
func (recurrence Recurrence) Next(after time.Time) (time.Time, bool) {
	if recurrence.Kind == RecurrenceKindOnce {
		if recurrence.At == nil || !recurrence.At.After(after) {
			return time.Time{}, false
		}
		return *recurrence.At, true
	}
	timeOfDay, err := time.Parse(timeOfDayLayout, recurrence.TimeOfDay)
	if err != nil {
		return time.Time{}, false
	}
	if recurrence.Kind == RecurrenceKindHourly {
		return recurrence.nextHour(after, timeOfDay)
	}
	// A week and a day covers a weekly schedule whose time passed today.
	for offset := 0; offset <= daysPerWeek; offset++ {
		candidate := time.Date(after.Year(), after.Month(), after.Day()+offset,
			timeOfDay.Hour(), timeOfDay.Minute(), 0, 0, after.Location())
		onDay := recurrence.Kind == RecurrenceKindDaily ||
			slices.Contains(recurrence.Weekdays, int(candidate.Weekday()))
		if onDay && candidate.After(after) {
			return candidate, true
		}
	}
	return time.Time{}, false
}

// nextHour returns the first run of an hourly schedule after a moment: at the
// minute of its time of day, every so many hours from its hour.
func (recurrence Recurrence) nextHour(after time.Time, timeOfDay time.Time) (time.Time, bool) {
	if !slices.Contains(hourIntervals, recurrence.EveryHours) {
		return time.Time{}, false
	}
	start := time.Date(after.Year(), after.Month(), after.Day(), after.Hour(), timeOfDay.Minute(), 0, 0, after.Location())
	// A day and an hour covers every interval, and the hour a change of
	// daylight saving time adds or takes.
	for offset := 0; offset <= hoursPerDay+1; offset++ {
		candidate := start.Add(time.Duration(offset) * time.Hour)
		fromFirst := (candidate.Hour() - timeOfDay.Hour() + hoursPerDay) % hoursPerDay
		if fromFirst%recurrence.EveryHours == 0 && candidate.After(after) {
			return candidate, true
		}
	}
	return time.Time{}, false
}

func (recurrence Recurrence) validate() error {
	switch recurrence.Kind {
	case RecurrenceKindOnce:
		if recurrence.At == nil {
			return invalid("choose the date and time of the run")
		}
		return nil
	case RecurrenceKindHourly:
		if _, err := time.Parse(timeOfDayLayout, recurrence.TimeOfDay); err != nil {
			return invalid("choose the time of the first run")
		}
		if !slices.Contains(hourIntervals, recurrence.EveryHours) {
			return invalid("choose how many hours apart the runs are")
		}
		return nil
	case RecurrenceKindDaily, RecurrenceKindWeekly:
		if _, err := time.Parse(timeOfDayLayout, recurrence.TimeOfDay); err != nil {
			return invalid("choose the time of the runs")
		}
		if recurrence.Kind == RecurrenceKindWeekly && len(recurrence.Weekdays) == 0 {
			return invalid("choose at least one day of the week")
		}
		return nil
	default:
		return invalid("unknown recurrence " + string(recurrence.Kind))
	}
}

// Schedule is a task to create later.
type Schedule struct {
	ID                       string     `json:"id"`
	ProjectID                string     `json:"projectId"`
	Title                    string     `json:"title"`
	Prompt                   string     `json:"prompt"`
	ProviderIdentifier       string     `json:"providerIdentifier"`
	ContextProfileIdentifier string     `json:"contextProfileIdentifier"`
	Recurrence               Recurrence `json:"recurrence"`
	Enabled                  bool       `json:"enabled"`
	NextRunAt                *time.Time `json:"nextRunAt"`
	LastRunAt                *time.Time `json:"lastRunAt"`
	// LastTaskID is the task the last run created.
	LastTaskID string `json:"lastTaskId"`
	// LastError tells why the last run created no task.
	LastError string    `json:"lastError"`
	CreatedAt time.Time `json:"createdAt"`
}

func (schedule Schedule) validate() error {
	switch {
	case strings.TrimSpace(schedule.Title) == "":
		return invalid("give the scheduled task a title")
	case strings.TrimSpace(schedule.Prompt) == "":
		return invalid("write what the agent should do")
	case schedule.ProjectID == "":
		return invalid("choose a project")
	}
	return schedule.Recurrence.validate()
}

func invalid(message string) error {
	return failures.New(failures.KindInvalidInput, message)
}
