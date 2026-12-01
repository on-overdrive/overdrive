package usage

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sort"
	"testing"
	"time"
)

// The backtest replays a recorded usage history: at regular moments of each
// five hour window, it projects the usage from what was known then and
// compares it with what was read later. Run it on the history kept in the
// settings, extracted as a JSON array of samples:
//
//	sqlite3 overdrive.db "select value from settings where key='usage.history'" > history.json
//	OVERDRIVE_USAGE_HISTORY=history.json OVERDRIVE_CLAUDE_PROJECTS=~/.claude/projects \
//	  go test -run TestBacktest -v ./src/features/usage
//
// Without the Claude Code transcripts, the projection does not know when
// the usage of a pause between two samples happened.
const (
	backtestHistoryVariable    = "OVERDRIVE_USAGE_HISTORY"
	backtestTranscriptVariable = "OVERDRIVE_CLAUDE_PROJECTS"
)

const (
	// backtestStep spaces the moments the projection is made at.
	backtestStep = 10 * time.Minute
	// backtestFirstShare is the most a window may have used at its first
	// reading for its start to be known.
	backtestFirstShare = 5
)

var backtestHorizons = []time.Duration{30 * time.Minute, time.Hour, 2 * time.Hour}

// forecaster gives the share expected at a later moment, from the readings
// known now and the local activity, nil when unknown.
type forecaster func(readings []reading, activity *localActivity, startsAt time.Time, resetsAt time.Time, now time.Time) func(time.Time) float64

// backtestWindow is a five hour window found in the history.
type backtestWindow struct {
	startsAt time.Time
	resetsAt time.Time
	readings []reading
	// complete is true when the history goes past the window, so its last
	// reading is about what it used in the end.
	complete bool
}

// fiveHourWindows splits the samples into windows. Samples keeping the reset
// time are grouped by it. Older ones are split where the share falls to zero
// or drops by a reset, or after five hours; such a window is taken to start
// at the reading before its first use.
func fiveHourWindows(samples []Sample) []backtestWindow {
	duration := windowDurations[WindowFiveHour]
	windows := []backtestWindow{}
	var current *backtestWindow
	closeCurrent := func() {
		if current != nil {
			current.complete = true
			windows = append(windows, *current)
			current = nil
		}
	}
	for position, sample := range samples {
		each := reading{at: sample.At, percentage: sample.FiveHour}
		if current != nil {
			previous := current.readings[len(current.readings)-1]
			known := !sample.FiveHourResetsAt.IsZero()
			if (known && !sample.FiveHourResetsAt.Equal(current.resetsAt)) ||
				(!known && (previous.percentage-each.percentage >= resetDrop || each.at.After(current.resetsAt))) {
				closeCurrent()
			}
		}
		if each.percentage == 0 && current == nil {
			continue
		}
		if current == nil {
			startsAt := each.at
			if !sample.FiveHourResetsAt.IsZero() {
				startsAt = sample.FiveHourResetsAt.Add(-duration)
			} else if position > 0 && each.at.Sub(samples[position-1].At) < duration {
				startsAt = samples[position-1].At
			}
			current = &backtestWindow{startsAt: startsAt, resetsAt: startsAt.Add(duration)}
		}
		current.readings = append(current.readings, each)
	}
	if current != nil {
		windows = append(windows, *current)
	}
	return windows
}

// shareAt interpolates the readings of a window; false outside of them.
func shareAt(readings []reading, moment time.Time) (float64, bool) {
	if len(readings) == 0 || moment.Before(readings[0].at) || moment.After(readings[len(readings)-1].at) {
		return 0, false
	}
	next := sort.Search(len(readings), func(position int) bool { return !readings[position].at.Before(moment) })
	if readings[next].at.Equal(moment) || next == 0 {
		return readings[next].percentage, true
	}
	previous := readings[next-1]
	fraction := float64(moment.Sub(previous.at)) / float64(readings[next].at.Sub(previous.at))
	return previous.percentage + fraction*(readings[next].percentage-previous.percentage), true
}

// pathAt reads a projected path at a moment, holding its last share after it.
func pathAt(path []WindowPoint, moment time.Time) float64 {
	asReadings := make([]reading, len(path))
	for position, point := range path {
		asReadings[position] = reading{at: point.At, percentage: point.Percentage}
	}
	if share, found := shareAt(asReadings, moment); found {
		return share
	}
	return path[len(path)-1].Percentage
}

// errorSummary accumulates the errors of a forecaster, in points of share.
type errorSummary struct {
	count    int
	absolute float64
	signed   float64
}

func (summary *errorSummary) add(predicted float64, actual float64) {
	summary.count++
	summary.absolute += math.Abs(predicted - actual)
	summary.signed += predicted - actual
}

func (summary errorSummary) mean() (float64, float64) {
	if summary.count == 0 {
		return 0, 0
	}
	return summary.absolute / float64(summary.count), summary.signed / float64(summary.count)
}

var backtestForecasters = []struct {
	name     string
	forecast forecaster
}{
	{"projection", func(readings []reading, activity *localActivity, startsAt time.Time, resetsAt time.Time, now time.Time) func(time.Time) float64 {
		projection := project(readings, activity, startsAt, resetsAt, now, forecastSettingsOf[WindowFiveHour])
		return func(moment time.Time) float64 { return pathAt(projection.Path, moment) }
	}},
	{"projection without transcripts", func(readings []reading, _ *localActivity, startsAt time.Time, resetsAt time.Time, now time.Time) func(time.Time) float64 {
		projection := project(readings, nil, startsAt, resetsAt, now, forecastSettingsOf[WindowFiveHour])
		return func(moment time.Time) float64 { return pathAt(projection.Path, moment) }
	}},
	// flat expects no more usage: the floor any forecast must beat.
	{"flat", func(readings []reading, _ *localActivity, _ time.Time, _ time.Time, now time.Time) func(time.Time) float64 {
		last := lastBefore(readings, now)
		return func(time.Time) float64 { return last.percentage }
	}},
	// linear extends the average pace of the window.
	{"linear", func(readings []reading, _ *localActivity, startsAt time.Time, _ time.Time, now time.Time) func(time.Time) float64 {
		last := lastBefore(readings, now)
		rate := last.percentage / now.Sub(startsAt).Hours()
		return func(moment time.Time) float64 { return math.Min(100, last.percentage+rate*moment.Sub(now).Hours()) }
	}},
}

func lastBefore(readings []reading, now time.Time) reading {
	last := reading{}
	for _, each := range readings {
		if !each.at.After(now) {
			last = each
		}
	}
	return last
}

func TestBacktest(t *testing.T) {
	path := os.Getenv(backtestHistoryVariable)
	if path == "" {
		t.Skip("set " + backtestHistoryVariable + " to a usage history to replay it")
	}
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var samples []Sample
	if err := json.Unmarshal(content, &samples); err != nil {
		t.Fatal(err)
	}
	sort.Slice(samples, func(left, right int) bool { return samples[left].At.Before(samples[right].At) })
	var activity *localActivity
	if directory := os.Getenv(backtestTranscriptVariable); directory != "" && len(samples) > 0 {
		activity = &localActivity{answers: readAnswers(directory, samples[0].At)}
	}
	readings := make([]reading, len(samples))
	for position, sample := range samples {
		readings[position] = reading{at: sample.At, percentage: sample.FiveHour}
	}

	horizons := make([][]errorSummary, len(backtestForecasters))
	atReset := make([]errorSummary, len(backtestForecasters))
	for position := range horizons {
		horizons[position] = make([]errorSummary, len(backtestHorizons))
	}
	for _, window := range fiveHourWindows(samples) {
		first, last := window.readings[0], window.readings[len(window.readings)-1]
		t.Logf("window %s → %s: %.0f%% → %.0f%% in %d readings, complete %v",
			window.startsAt.Format("Mon 15:04"), window.resetsAt.Format("15:04"), first.percentage, last.percentage, len(window.readings), window.complete)
		if first.percentage > backtestFirstShare {
			continue
		}
		for now := first.at; !now.After(last.at); now = now.Add(backtestStep) {
			known := []reading{}
			for _, each := range readings {
				if !each.at.After(now) && !each.at.Before(now.Add(-learningSpan)) {
					known = append(known, each)
				}
			}
			for forecasterPosition, candidate := range backtestForecasters {
				forecast := candidate.forecast(known, activity, window.startsAt, window.resetsAt, now)
				for horizonPosition, horizon := range backtestHorizons {
					if actual, found := shareAt(window.readings, now.Add(horizon)); found {
						horizons[forecasterPosition][horizonPosition].add(forecast(now.Add(horizon)), actual)
					}
				}
				if window.complete {
					atReset[forecasterPosition].add(forecast(window.resetsAt), last.percentage)
				}
			}
		}
	}
	for position, candidate := range backtestForecasters {
		line := candidate.name + ":"
		for horizonPosition, horizon := range backtestHorizons {
			absolute, signed := horizons[position][horizonPosition].mean()
			line += " +" + horizon.String() + " " + formatError(absolute, signed, horizons[position][horizonPosition].count)
		}
		absolute, signed := atReset[position].mean()
		t.Log(line + " | reset " + formatError(absolute, signed, atReset[position].count))
	}
}

func formatError(absolute float64, signed float64, count int) string {
	return fmt.Sprintf("±%.1f (bias %+.1f, n=%d)", absolute, signed, count)
}
