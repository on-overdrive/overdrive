package usage

import (
	"math"
	"sort"
	"time"
)

const (
	// workingSilence is how long an agent in the middle of a turn may stay
	// silent, running a tool, before it is taken for stopped.
	workingSilence = 5 * time.Minute
	// ownPaceSpan is the latest work of an agent its own pace is read from;
	// the pace expected of its model, effort and context weighs as much.
	ownPaceSpan = 10 * time.Minute
	// habitPrior is the time a model and effort need at work before their own
	// habits outweigh those of every agent.
	habitPrior = 15 * time.Minute
	// liveMomentum is how long the agents at work are expected to go on: the
	// weight of their pace is divided by e after this time.
	liveMomentum = 20 * time.Minute
	// maximumHiddenShare bounds what was used since the limit last moved: the
	// next percent has not been reported yet.
	maximumHiddenShare = 0.9
)

// workKind is what sets the pace of an agent beside its context.
type workKind struct {
	model  string
	effort string
}

// workHabit adds up what agents did over a time at work.
type workHabit struct {
	hours           float64
	answers         float64
	output          float64
	cacheWrites     float64
	longCacheWrites float64
}

func (habit *workHabit) add(each answer, elapsed time.Duration) {
	habit.hours += elapsed.Hours()
	habit.answers++
	habit.output += float64(each.usage.Output)
	habit.cacheWrites += float64(each.usage.CacheCreation)
	habit.longCacheWrites += float64(each.longCacheWrites)
}

// livePace is the share of the limit the agents at work use per hour: the sum
// over each of them, subagents included. Zero when none works, or when the
// price of a percent is unknown.
//
// The past pace of the account follows the agents late: three more agents, or
// a context twice as large, show in it once the limit is close.
func (activity *localActivity) livePace(now time.Time) float64 {
	if activity == nil || activity.dollarsPerPercent <= 0 {
		return 0
	}
	known := activity.until(now)
	habits, everyone := habitsOf(known)
	dollarsPerHour := 0.0
	for _, work := range agentsAtWork(known, now) {
		latest := work[len(work)-1]
		expected := expectedPace(latest, habits[workKind{model: latest.model, effort: latest.effort}], everyone)
		// The first answer paid for the work before it, and maybe for writing
		// a cold context again: only what follows tells a pace.
		spent := 0.0
		for _, each := range work[1:] {
			spent += each.cost
		}
		span := now.Sub(work[0].at).Hours()
		dollarsPerHour += (spent + expected*ownPaceSpan.Hours()) / (span + ownPaceSpan.Hours())
	}
	return dollarsPerHour / activity.dollarsPerPercent
}

// hiddenShare is what was used since a limit reached the share it reports:
// Claude Code rounds it down, so 99% may be about to become 100%.
func (activity *localActivity) hiddenShare(since time.Time, now time.Time) float64 {
	if activity == nil || activity.dollarsPerPercent <= 0 {
		return 0
	}
	spent := costBetween(activity.answers, since, now)
	return math.Min(spent/activity.dollarsPerPercent, maximumHiddenShare)
}

// until returns the answers given until a moment.
func (activity *localActivity) until(now time.Time) []answer {
	return activity.answers[:answersUntil(activity.answers, now)]
}

// answersUntil counts the answers given until a moment, oldest first.
func answersUntil(answers []answer, moment time.Time) int {
	return sort.Search(len(answers), func(position int) bool { return answers[position].at.After(moment) })
}

// costBetween is the price of the answers given after a moment, until another.
func costBetween(answers []answer, from time.Time, to time.Time) float64 {
	cost := 0.0
	for position := answersUntil(answers, from); position < len(answers) && !answers[position].at.After(to); position++ {
		cost += answers[position].cost
	}
	return cost
}

// agentsAtWork returns the latest answers of each agent in the middle of a
// turn, oldest first: its last answer called a tool, not long ago.
func agentsAtWork(answers []answer, now time.Time) map[string][]answer {
	byTranscript := map[string][]answer{}
	for _, each := range answers[answersUntil(answers, now.Add(-ownPaceSpan)):] {
		byTranscript[each.transcript] = append(byTranscript[each.transcript], each)
	}
	for transcript, work := range byTranscript {
		latest := work[len(work)-1]
		if !latest.continues || now.Sub(latest.at) > workingSilence {
			delete(byTranscript, transcript)
		}
	}
	return byTranscript
}

// habitsOf learns how agents work, by model and effort, and all together:
// the time between two answers of a turn, and what the second one wrote.
func habitsOf(answers []answer) (map[workKind]workHabit, workHabit) {
	habits := map[workKind]workHabit{}
	everyone := workHabit{}
	previous := map[string]answer{}
	for _, each := range answers {
		before, found := previous[each.transcript]
		previous[each.transcript] = each
		elapsed := each.at.Sub(before.at)
		if !found || !before.continues || !each.priced || elapsed > workingSilence {
			continue
		}
		kind := workKind{model: each.model, effort: each.effort}
		habit := habits[kind]
		habit.add(each, elapsed)
		habits[kind] = habit
		everyone.add(each, elapsed)
	}
	return habits, everyone
}

// expectedPace is what an agent should cost per hour, in dollars: each answer
// reads its whole context again, at the price of its model, and writes what
// its model and effort usually do.
func expectedPace(latest answer, habit workHabit, everyone workHabit) float64 {
	if everyone.hours == 0 {
		return 0
	}
	perHour := func(own float64, all float64) float64 {
		prior := habitPrior.Hours()
		return (own + prior*all/everyone.hours) / (habit.hours + prior)
	}
	context := latest.usage.Input + latest.usage.CacheRead + latest.usage.CacheCreation
	tokens := Tokens{
		Output:        int64(perHour(habit.output, everyone.output)),
		CacheCreation: int64(perHour(habit.cacheWrites, everyone.cacheWrites)),
		CacheRead:     int64(perHour(habit.answers, everyone.answers) * float64(context)),
	}
	dollars, _ := costOf(latest.model, latest.speed, tokens, int64(perHour(habit.longCacheWrites, everyone.longCacheWrites)))
	return dollars
}
