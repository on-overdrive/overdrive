package usage

import (
	"math"
	"sort"
	"time"
)

// Projection tells where the usage of a window is heading.
//
// Usage comes in bursts and follows the day: heavy while working, nothing at
// night. So rather than extend a line, the projection starts at the pace of
// the agents at work, see livePace, which fades into the recent pace, then
// into the usual pace of each hour of the day, learnt from the history of the
// window.
type Projection struct {
	// RatePerHour is the share of the limit used per hour now: by the agents at
	// work, or lately, recent usage weighing most, when that is more.
	RatePerHour float64 `json:"ratePerHour"`
	// LimitAt is when the limit would be reached, nil when not before the reset.
	LimitAt *time.Time `json:"limitAt"`
	// PercentageAtReset is the share expected when the window resets, capped at 100.
	PercentageAtReset float64 `json:"percentageAtReset"`
	// Path is the expected usage from now to the limit or the reset.
	Path []WindowPoint `json:"path"`
}

// forecastSettings tune the projection to the length of a window.
type forecastSettings struct {
	// recentHalfLife is the age at which usage counts half in the recent pace.
	recentHalfLife time.Duration
	// momentum is how long the recent pace lasts before the usual pace of the
	// hour takes over; its weight is divided by e after this time.
	momentum time.Duration
	// window is the length of the window, the least time between two resets.
	window time.Duration
}

var forecastSettingsOf = map[string]forecastSettings{
	WindowFiveHour: {recentHalfLife: 30 * time.Minute, momentum: time.Hour, window: windowDurations[WindowFiveHour]},
	WindowSevenDay: {recentHalfLife: 3 * time.Hour, momentum: time.Hour, window: windowDurations[WindowSevenDay]},
}

const (
	// activityGap is the longest pause between two samples of a steady usage;
	// it also slices a longer pause to place its usage.
	activityGap = 15 * time.Minute
	// learningSpan is the history the projection learns from: a little more
	// than the seven day window, so that old habits stop weighing.
	learningSpan = 8 * 24 * time.Hour
	// profileSpan is the history needed to learn the usual pace of each hour.
	profileSpan = 24 * time.Hour
	// profilePrior is the observed time an hour of the day needs before its
	// own pace outweighs the average pace, so a rare hour is not trusted.
	profilePrior = time.Hour
	// forecastSteps divides the time to the reset into the longest steps.
	forecastSteps = 120
	// shortestForecastStep is the first step: the limit may be minutes away.
	shortestForecastStep = time.Minute
	// forecastStepGrowth divides the time already projected into the next
	// step, so that the steps lengthen as the projection gets less precise.
	forecastStepGrowth = 10
	// resetDrop is the smallest drop of the share taken for a reset: Claude
	// Code rounds the share, which can fall back a point within a window.
	resetDrop = 5
)

// reading is the share of a window used at a moment.
type reading struct {
	at         time.Time
	percentage float64
	// resets marks the known start of a window.
	resets bool
}

// segment is the share of the limit used during a span of time.
type segment struct {
	from time.Time
	to   time.Time
	used float64
}

func (each segment) hours() float64 { return each.to.Sub(each.from).Hours() }

// project tells where a window is heading, from the readings of its usage
// over the whole history; those of the window are after startsAt. The local
// activity, nil when unknown, tells when the usage between two distant
// readings happened. Nil when the window has no reading yet.
func project(readings []reading, activity *localActivity, startsAt time.Time, resetsAt time.Time, now time.Time, settings forecastSettings) *Projection {
	if !resetsAt.After(now) {
		return nil
	}
	readings = withWindowStart(readings, startsAt, now)
	last := readings[len(readings)-1]
	if !last.at.After(startsAt) {
		return nil
	}

	segments := segmentsOf(readings, activity, now, settings.window)
	recent := recentPace(segments, now, settings.recentHalfLife)
	usual := usualPaceOf(segments)

	// The agents of this computer are not the whole account: the recent pace
	// counts the others too.
	live := activity.livePace(now)
	present := math.Max(live, recent)

	level := last.percentage
	if level < 100 {
		level = math.Min(level+activity.hiddenShare(reachedAt(readings), now), 100)
	}
	projection := &Projection{RatePerHour: present, Path: []WindowPoint{{At: now, Percentage: level}}}
	longestStep := resetsAt.Sub(now) / forecastSteps
	step := time.Duration(0)
	for moment := now; moment.Before(resetsAt); moment = moment.Add(step) {
		step = min(max(moment.Sub(now)/forecastStepGrowth, shortestForecastStep), max(longestStep, shortestForecastStep), resetsAt.Sub(moment))
		middle := moment.Add(step / 2)
		rate := fade(middle.Sub(now), settings.momentum, recent, usual(middle))
		if live > 0 {
			rate = fade(middle.Sub(now), liveMomentum, present, rate)
		}
		next := level + rate*step.Hours()
		if next >= 100 {
			limitAt := moment.Add(time.Duration(float64(step) * (100 - level) / (next - level)))
			projection.LimitAt = &limitAt
			projection.PercentageAtReset = 100
			projection.Path = append(projection.Path, WindowPoint{At: limitAt, Percentage: 100})
			return projection
		}
		level = next
		projection.Path = append(projection.Path, WindowPoint{At: moment.Add(step), Percentage: level})
	}
	projection.PercentageAtReset = level
	return projection
}

// fade goes from a pace to another as time passes, the weight of the first
// divided by e after each momentum.
func fade(elapsed time.Duration, momentum time.Duration, from float64, to float64) float64 {
	weight := math.Exp(-float64(elapsed) / float64(momentum))
	return weight*from + (1-weight)*to
}

// reachedAt is when the share of the last reading was first read.
func reachedAt(readings []reading) time.Time {
	position := len(readings) - 1
	for position > 0 && readings[position-1].percentage == readings[position].percentage {
		position--
	}
	return readings[position].at
}

// withWindowStart sorts the readings until now and adds the start of the
// window, where nothing was used yet.
func withWindowStart(readings []reading, startsAt time.Time, now time.Time) []reading {
	sorted := make([]reading, 0, len(readings)+1)
	sorted = append(sorted, reading{at: startsAt.In(now.Location()), resets: true})
	for _, each := range readings {
		if !each.at.After(now) && !each.at.Equal(startsAt) {
			// The hours of the day are those of now.
			sorted = append(sorted, reading{at: each.at.In(now.Location()), percentage: each.percentage})
		}
	}
	sort.SliceStable(sorted, func(left, right int) bool { return sorted[left].at.Before(sorted[right].at) })
	return sorted
}

// segmentsOf turns the readings into what was used between them, then the
// idle time until now. A large drop is a reset, what was used is the new
// share, unless the last reset is less than a window old: the drop is then a
// session reporting late, and nothing was used, as after a small drop, from
// rounding, until the share passes its highest again.
//
// Samples come only while a Claude Code session of Overdrive reports its
// status line, so a longer pause hides when its usage happened: see
// spreadOverGap.
func segmentsOf(readings []reading, activity *localActivity, now time.Time, window time.Duration) []segment {
	segments := []segment{}
	// level is the highest share since the last reset.
	level := readings[0].percentage
	var resetAt time.Time
	for position := 1; position < len(readings); position++ {
		previous, current := readings[position-1], readings[position]
		used := 0.0
		dropped := current.percentage-level <= -resetDrop
		switch {
		case current.resets || dropped && (resetAt.IsZero() || current.at.Sub(resetAt) >= window):
			used, level, resetAt = current.percentage, current.percentage, current.at
		case current.percentage > level:
			used, level = current.percentage-level, current.percentage
		}
		switch {
		case current.at.Sub(previous.at) > activityGap && used > 0:
			segments = append(segments, spreadOverGap(previous.at, current.at, used, activity)...)
		case current.at.After(previous.at):
			segments = append(segments, segment{from: previous.at, to: current.at, used: used})
		}
	}
	if last := readings[len(readings)-1]; now.After(last.at) {
		segments = append(segments, segment{from: last.at, to: now})
	}
	return segments
}

// spreadOverGap places what was used during a pause between two samples.
//
// The Claude Code transcripts of this computer tell when it worked, inside
// Overdrive or not: the usage follows their answers, slice by slice. When
// they show nothing, the usage came from elsewhere, claude.ai or another
// computer, at an unknown time: it is spread evenly, so that it counts in
// the usual pace without faking a recent burst. Without transcripts, the
// usage is taken to have happened just before the second sample.
func spreadOverGap(from time.Time, to time.Time, used float64, activity *localActivity) []segment {
	if activity == nil {
		resumedAt := to.Add(-activityGap)
		return []segment{{from: from, to: resumedAt}, {from: resumedAt, to: to, used: used}}
	}
	slices := []segment{}
	weights := []float64{}
	total := 0.0
	for cursor := from; cursor.Before(to); cursor = cursor.Add(activityGap) {
		next := cursor.Add(activityGap)
		if next.After(to) {
			next = to
		}
		weight := activity.between(cursor, next)
		slices = append(slices, segment{from: cursor, to: next})
		weights = append(weights, weight)
		total += weight
	}
	if total == 0 {
		return []segment{{from: from, to: to, used: used}}
	}
	for position := range slices {
		slices[position].used = used * weights[position] / total
	}
	return slices
}

// recentPace is the share used per hour, each segment weighing less as it
// ages, by half every halfLife.
func recentPace(segments []segment, now time.Time, halfLife time.Duration) float64 {
	var used, hours float64
	for _, each := range segments {
		age := now.Sub(each.from.Add(each.to.Sub(each.from) / 2))
		weight := math.Exp2(-float64(age) / float64(halfLife))
		used += weight * each.used
		hours += weight * each.hours()
	}
	if hours == 0 {
		return 0
	}
	return used / hours
}

// usualPaceOf learns the pace of each hour of the day from a day of history
// or more; with less, it is the average pace. An hour seen little leans on
// the average.
func usualPaceOf(segments []segment) func(time.Time) float64 {
	if len(segments) == 0 {
		return func(time.Time) float64 { return 0 }
	}
	var totalUsed, totalHours float64
	for _, each := range segments {
		totalUsed += each.used
		totalHours += each.hours()
	}
	average := 0.0
	if totalHours > 0 {
		average = totalUsed / totalHours
	}
	if segments[len(segments)-1].to.Sub(segments[0].from) < profileSpan {
		return func(time.Time) float64 { return average }
	}

	var used, hours [24]float64
	for _, each := range segments {
		rate := 0.0
		if each.hours() > 0 {
			rate = each.used / each.hours()
		}
		// Spread the segment over the hours of the day it covers.
		for cursor := each.from; cursor.Before(each.to); {
			next := cursor.Truncate(time.Hour).Add(time.Hour)
			if next.After(each.to) {
				next = each.to
			}
			hour := cursor.Hour()
			span := next.Sub(cursor).Hours()
			used[hour] += rate * span
			hours[hour] += span
			cursor = next
		}
	}
	prior := profilePrior.Hours()
	var paces [24]float64
	for hour := range paces {
		paces[hour] = (used[hour] + prior*average) / (hours[hour] + prior)
	}
	return func(moment time.Time) float64 { return paces[moment.Hour()] }
}
