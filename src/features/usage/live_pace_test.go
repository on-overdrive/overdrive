package usage

import (
	"fmt"
	"testing"
	"time"
)

// turnOf answers every thirty seconds until a moment, each answer reading the
// context again and writing a thousand tokens, in the middle of a turn.
func turnOf(transcript string, model string, effort string, context int64, from time.Time, to time.Time) []answer {
	answers := []answer{}
	for at := from; !at.After(to); at = at.Add(30 * time.Second) {
		usage := Tokens{Output: 1000, CacheRead: context}
		cost, priced := costOf(model, "", usage, 0)
		answers = append(answers, answer{at: at, transcript: transcript, model: model, effort: effort, continues: true, usage: usage, cost: cost, priced: priced})
	}
	return answers
}

func activityOf(dollarsPerPercent float64, turns ...[]answer) *localActivity {
	activity := &localActivity{dollarsPerPercent: dollarsPerPercent}
	for _, turn := range turns {
		activity.answers = append(activity.answers, turn...)
	}
	sortAnswers(activity.answers)
	return activity
}

// withoutPrice forgets the price of a percent, and with it the agents at work.
func withoutPrice(activity *localActivity) *localActivity {
	if activity == nil {
		return nil
	}
	return &localActivity{answers: activity.answers}
}

// Seven days used at a quiet pace up to 99%, then four agents with large
// contexts: the last percent goes in minutes, not at the pace of the week.
func TestProjectReachesTheLimitAtThePaceOfTheAgentsAtWork(t *testing.T) {
	start := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	reset := start.Add(7 * 24 * time.Hour)
	now := reset.Add(-2 * time.Hour)
	readings := []reading{}
	for hour := 1; hour <= 165; hour++ {
		readings = append(readings, reading{at: start.Add(time.Duration(hour) * time.Hour), percentage: float64(hour * 98 / 165)})
	}
	readings = append(readings, reading{at: now.Add(-2 * time.Minute), percentage: 99})
	turns := [][]answer{}
	for agent := 0; agent < 4; agent++ {
		turns = append(turns, turnOf(fmt.Sprint(agent), "claude-opus-5-5", "high", 400_000, now.Add(-10*time.Minute), now))
	}
	activity := activityOf(2.8, turns...)

	settings := forecastSettingsOf[WindowSevenDay]
	quiet := project(readings, withoutPrice(activity), start, reset, now, settings)
	if quiet.LimitAt != nil && quiet.LimitAt.Sub(now) < 10*time.Minute {
		t.Fatalf("limit in %v without the agents, want the case to need them", quiet.LimitAt.Sub(now))
	}
	// Each answer costs 0.1 dollar: 48 dollars an hour, about 17 points. Two
	// minutes of them already used more than half of the last point.
	busy := project(readings, activity, start, reset, now, settings)
	if busy.LimitAt == nil || busy.LimitAt.Sub(now) > 3*time.Minute {
		t.Fatalf("projection = %+v, want the limit within three minutes", busy)
	}
	if !near(busy.RatePerHour, 48/2.8, 1) {
		t.Fatalf("rate = %v, want about %v", busy.RatePerHour, 48/2.8)
	}
}

func TestLivePaceFollowsTheAgentsAtWork(t *testing.T) {
	now := time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)
	yesterday := now.Add(-24 * time.Hour)
	// Every effort and model has a past; high effort writes three times more.
	medium := turnOf("past medium", "claude-opus-5-5", "medium", 100_000, yesterday, yesterday.Add(2*time.Hour))
	high := turnOf("past high", "claude-opus-5-5", "high", 100_000, yesterday, yesterday.Add(2*time.Hour))
	for position := range high {
		high[position].usage.Output *= 3
	}
	// An agent that just started has no pace of its own yet.
	starting := func(transcript string, model string, effort string, context int64) []answer {
		return turnOf(transcript, model, effort, context, now, now)
	}
	pace := func(turns ...[]answer) float64 {
		return activityOf(1, append(turns, medium, high)...).livePace(now)
	}

	reference := pace(starting("a", "claude-opus-5-5", "medium", 100_000))
	if reference <= 0 {
		t.Fatalf("pace = %v, want one", reference)
	}
	if got := pace(starting("a", "claude-opus-5-5", "medium", 100_000), starting("b", "claude-opus-5-5", "medium", 100_000)); !near(got, 2*reference, 0.01) {
		t.Errorf("pace of two agents = %v, want twice %v", got, reference)
	}
	if got := pace(starting("a", "claude-opus-5-5", "medium", 400_000)); got <= 1.5*reference {
		t.Errorf("pace with a large context = %v, want well over %v", got, reference)
	}
	if got := pace(starting("a", "claude-opus-5-5", "high", 100_000)); got <= 1.5*reference {
		t.Errorf("pace at a high effort = %v, want well over %v", got, reference)
	}
	if got := pace(starting("a", "claude-haiku-5-5", "medium", 100_000)); got >= reference/5 {
		t.Errorf("pace of a small model = %v, want far under %v", got, reference)
	}
}

func TestLivePaceLeavesOutTheAgentsNotWorking(t *testing.T) {
	now := time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)
	turn := func(to time.Time) []answer {
		return turnOf("agent", "claude-opus-5-5", "high", 200_000, to.Add(-5*time.Minute), to)
	}
	finished := turn(now)
	finished[len(finished)-1].continues = false
	cases := []struct {
		name     string
		activity *localActivity
		working  bool
	}{
		{"in the middle of a turn", activityOf(1, turn(now)), true},
		{"waiting for the user", activityOf(1, finished), false},
		{"silent for long", activityOf(1, turn(now.Add(-workingSilence-time.Minute))), false},
		{"without the price of a percent", activityOf(0, turn(now)), false},
		{"without transcripts", nil, false},
	}
	for _, each := range cases {
		t.Run(each.name, func(t *testing.T) {
			if got := each.activity.livePace(now); (got > 0) != each.working {
				t.Fatalf("pace = %v, want working %v", got, each.working)
			}
		})
	}
}

func TestHiddenShareStaysUnderTheNextPercent(t *testing.T) {
	now := time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC)
	since := now.Add(-10 * time.Minute)
	activity := activityOf(2, []answer{{at: since, cost: 5}, {at: now.Add(-time.Minute), cost: 1}, {at: now.Add(time.Minute), cost: 5}})
	if got := activity.hiddenShare(since, now); got != 0.5 {
		t.Fatalf("hidden share = %v, want 0.5", got)
	}
	activity.dollarsPerPercent = 0.1
	if got := activity.hiddenShare(since, now); got != maximumHiddenShare {
		t.Fatalf("hidden share = %v, want at most %v", got, maximumHiddenShare)
	}
}
