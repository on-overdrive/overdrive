// Package activity keeps what the user did each day: the sessions of the
// agents, the commits and their lines, and the pull requests.
package activity

import "time"

const dayLayout = "2006-01-02"

// Day counts what the user did on one day.
type Day struct {
	// Day is the local date, as 2006-01-02.
	Day string `json:"day"`
	// Sessions counts the conversations with an agent that went on that day.
	Sessions     int `json:"sessions"`
	Commits      int `json:"commits"`
	LinesAdded   int `json:"linesAdded"`
	LinesRemoved int `json:"linesRemoved"`
	// PullRequestsOpened and PullRequestsMerged count those the user wrote.
	PullRequestsOpened int `json:"pullRequestsOpened"`
	PullRequestsMerged int `json:"pullRequestsMerged"`
}

// History is every day with some activity, oldest first.
type History struct {
	Days []Day `json:"days"`
	// Problems tells what the last reading could not read.
	Problems []string `json:"problems"`
}

// dayCounter adds up the activity of one source by local day.
type dayCounter map[string]*Day

func (counter dayCounter) on(moment time.Time) *Day {
	return counter.onDay(moment.Local().Format(dayLayout))
}

func (counter dayCounter) onDay(day string) *Day {
	counted, found := counter[day]
	if !found {
		counted = &Day{Day: day}
		counter[day] = counted
	}
	return counted
}
