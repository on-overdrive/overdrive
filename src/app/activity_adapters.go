package app

import (
	"time"

	"github.com/overdrive-app/overdrive/src/features/activity"
	"github.com/overdrive-app/overdrive/src/features/agents/claudecode"
	"github.com/overdrive-app/overdrive/src/features/reviews"
	"github.com/overdrive-app/overdrive/src/features/sessions"
	"github.com/overdrive-app/overdrive/src/features/usage"
)

// otherAgentsSource names the sessions of the agents other than Claude Code.
const otherAgentsSource = "other-agents"

// activitySessions counts the sessions of Claude Code from its transcripts,
// as the tokens are, and those of the other agents from what ran in Overdrive.
type activitySessions struct {
	usage      *usage.Tracker
	repository *sessions.Repository
}

func (adapter activitySessions) SessionCounts() ([]activity.SessionCount, error) {
	others, err := adapter.repository.CountByDayExcept(claudecode.Identifier)
	if err != nil {
		return nil, err
	}
	counts := []activity.SessionCount{}
	for day, count := range adapter.usage.ConversationsByDay() {
		counts = append(counts, activity.SessionCount{Source: claudecode.Identifier, Day: day, Count: count})
	}
	for day, count := range others {
		counts = append(counts, activity.SessionCount{Source: otherAgentsSource, Day: day, Count: count})
	}
	return counts, nil
}

// activityForges reads the pull requests of the user on the connected forges.
type activityForges struct {
	reviews *reviews.Service
}

func (adapter activityForges) AuthoredPullRequests(since func(forge string) time.Time) []activity.ForgeReading {
	readings := []activity.ForgeReading{}
	for _, reading := range reviews.ReadAuthored(adapter.reviews, since) {
		pulls := make([]activity.PullRequest, 0, len(reading.PullRequests))
		for _, pull := range reading.PullRequests {
			pulls = append(pulls, activity.PullRequest{OpenedAt: pull.CreatedAt, MergedAt: pull.MergedAt})
		}
		readings = append(readings, activity.ForgeReading{Forge: reading.Forge, PullRequests: pulls, Err: reading.Err})
	}
	return readings
}
