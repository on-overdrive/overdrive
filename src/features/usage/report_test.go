package usage

import (
	"math"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

// steadyReadings samples a usage of rate points an hour, every five
// minutes from one moment to another, starting at a share.
func steadyReadings(from time.Time, to time.Time, start float64, rate float64) []reading {
	readings := []reading{}
	for moment := from; !moment.After(to); moment = moment.Add(5 * time.Minute) {
		readings = append(readings, reading{at: moment, percentage: start + rate*moment.Sub(from).Hours()})
	}
	return readings
}

func near(got float64, want float64, tolerance float64) bool {
	return got >= want-tolerance && got <= want+tolerance
}

func TestProjectFindsWhenASteadyPaceReachesTheLimit(t *testing.T) {
	start := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	reset := start.Add(5 * time.Hour)
	now := start.Add(2 * time.Hour)
	// Twenty points an hour since the start: the limit falls at the reset.
	readings := steadyReadings(start.Add(5*time.Minute), now, 5.0/3, 20)
	projection := project(readings, nil, start, reset, now, forecastSettingsOf[WindowFiveHour])
	if projection == nil || projection.LimitAt == nil {
		t.Fatalf("projection = %+v, want a limit", projection)
	}
	if got := projection.LimitAt.Sub(start); got < 4*time.Hour+50*time.Minute || got > 5*time.Hour {
		t.Fatalf("limit %v after the start, want about 5h", got)
	}
	if !near(projection.RatePerHour, 20, 0.01) {
		t.Fatalf("rate = %v, want 20", projection.RatePerHour)
	}
	if path := projection.Path; path[0].Percentage != readings[len(readings)-1].percentage || path[len(path)-1].Percentage != 100 {
		t.Fatalf("path from %+v to %+v", path[0], path[len(path)-1])
	}

	slow := project(steadyReadings(start.Add(5*time.Minute), now, 5.0/12, 5), nil, start, reset, now, forecastSettingsOf[WindowFiveHour])
	if slow.LimitAt != nil || !near(slow.PercentageAtReset, 25, 0.5) {
		t.Fatalf("slow projection = %+v, want 25%% at the reset", slow.PercentageAtReset)
	}

	if project(nil, nil, start, reset, now, forecastSettingsOf[WindowFiveHour]) != nil {
		t.Fatal("a window without readings has a projection")
	}
}

func TestProjectSlowsDownAfterABurst(t *testing.T) {
	start := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	reset := start.Add(5 * time.Hour)
	// Forty points in the first hour, then nothing for an hour.
	readings := steadyReadings(start.Add(5*time.Minute), start.Add(time.Hour), 40.0/12, 40)
	now := start.Add(2 * time.Hour)
	projection := project(readings, nil, start, reset, now, forecastSettingsOf[WindowFiveHour])
	// A line through the window would reach the limit; the pause tells it slowed.
	if projection.LimitAt != nil || projection.RatePerHour > 10 {
		t.Fatalf("projection after a pause = %+v", projection)
	}
}

func TestProjectFollowsTheHoursOfTheDay(t *testing.T) {
	// Three days working from 9:00 to 18:00 at two points an hour, nothing
	// at night; the seven day window started on the first morning.
	start := time.Date(2026, 11, 23, 9, 0, 0, 0, time.UTC)
	reset := start.Add(7 * 24 * time.Hour)
	var readings []reading
	level := 0.0
	for day := 0; day < 4; day++ {
		morning := start.Add(time.Duration(day) * 24 * time.Hour)
		readings = append(readings, steadyReadings(morning, morning.Add(9*time.Hour), level, 2)...)
		level += 18
	}
	now := readings[len(readings)-1].at // 18:00 on the fourth day, 72 points used
	projection := project(readings, nil, start, reset, now, forecastSettingsOf[WindowSevenDay])

	// A line at two points an hour would reach the limit the next morning;
	// three more working days add 54 points, before the reset at 9:00.
	if projection.LimitAt == nil || projection.LimitAt.Sub(now) < 12*time.Hour {
		t.Fatalf("limit at %v, want not before the next working day", projection.LimitAt)
	}
	overnight := 0.0
	for _, each := range projection.Path {
		if each.At.Before(now.Add(14 * time.Hour)) {
			overnight = each.Percentage
		}
	}
	if overnight-72 > 6 {
		t.Fatalf("%.1f points used overnight, want few", overnight-72)
	}
}

func TestAppendSampleSkipsRepeatsAndForgetsOldSamples(t *testing.T) {
	now := time.Now()
	samples, _ := appendSample(nil, Sample{At: now.Add(-historyRetention - time.Hour), FiveHour: 1})
	samples, added := appendSample(samples, Sample{At: now, FiveHour: 2})
	if !added || len(samples) != 1 {
		t.Fatalf("samples = %+v, want the old one forgotten", samples)
	}
	if _, added := appendSample(samples, Sample{At: now.Add(time.Second), FiveHour: 2}); added {
		t.Fatal("a repeated sample was kept")
	}
}

func TestCountTokensAddsEachAnswerOnce(t *testing.T) {
	directory := t.TempDir()
	project := filepath.Join(directory, "-work")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	since := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	line := func(id string, at string, output int) string {
		return `{"type":"assistant","timestamp":"` + at + `","requestId":"req_` + id + `","message":{"id":"msg_` + id + `","usage":{"input_tokens":10,"output_tokens":` + strconv.Itoa(output) + `,"cache_creation_input_tokens":100,"cache_read_input_tokens":1000}}}` + "\n"
	}
	content := line("old", "2026-11-28T09:00:00Z", 5) + line("a", "2026-11-28T10:30:00Z", 50) + line("a", "2026-11-28T10:30:01Z", 50) + line("b", "2026-11-28T11:00:00Z", 70)
	if err := os.WriteFile(filepath.Join(project, "session.jsonl"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	tokens := tokensSince((&transcriptLogs{}).readAnswers(directory, since), since)
	if tokens.Output != 120 || tokens.Input != 20 || tokens.Total != 20+120+200+2000 {
		t.Fatalf("tokens = %+v", tokens)
	}
}

func TestSegmentsTakeASmallDropForRounding(t *testing.T) {
	start := time.Date(2026, 11, 29, 19, 0, 0, 0, time.UTC)
	readings := []reading{
		{at: start, percentage: 44},
		{at: start.Add(time.Minute), percentage: 43},
		{at: start.Add(2 * time.Minute), percentage: 44},
		{at: start.Add(3 * time.Minute), percentage: 2},
	}
	used := 0.0
	for _, each := range segmentsOf(readings, nil, start.Add(3*time.Minute), 5*time.Hour) {
		used += each.used
	}
	// Nothing used back to the share before the rounding, then two in the
	// new window.
	if used != 2 {
		t.Fatalf("used = %v, want 2", used)
	}
}

func TestSegmentsTakeADropSoonAfterAResetForALateSession(t *testing.T) {
	start := time.Date(2026, 11, 29, 19, 0, 0, 0, time.UTC)
	readings := []reading{{at: start, percentage: 40}, {at: start.Add(time.Minute), resets: true}}
	// Two sessions: one up to date, one repeating the end of the last window.
	for minute := 2; minute <= 10; minute++ {
		readings = append(readings,
			reading{at: start.Add(time.Duration(minute) * time.Minute), percentage: float64(minute)},
			reading{at: start.Add(time.Duration(minute)*time.Minute + time.Second), percentage: 40})
	}
	used := 0.0
	for _, each := range segmentsOf(readings, nil, start.Add(11*time.Minute), 5*time.Hour) {
		used += each.used
	}
	// The window restarts at zero; the late session counts once, at 40.
	if used != 40 {
		t.Fatalf("used = %v, want 40", used)
	}
}

func TestSegmentsPlaceTheUsageOfAPause(t *testing.T) {
	night := time.Date(2026, 11, 30, 23, 0, 0, 0, time.UTC)
	morning := night.Add(10 * time.Hour)
	readings := []reading{{at: night, percentage: 53}, {at: morning, percentage: 56}}
	usedDuring := func(segments []segment, from time.Time, to time.Time) float64 {
		used := 0.0
		for _, each := range segments {
			if !each.from.Before(from) && !each.to.After(to) {
				used += each.used
			}
		}
		return used
	}

	// Nothing ran here: the three points came from elsewhere, at any time.
	elsewhere := segmentsOf(readings, &localActivity{}, morning, 5*time.Hour)
	if len(elsewhere) != 1 || elsewhere[0].used != 3 || !elsewhere[0].from.Equal(night) {
		t.Fatalf("segments = %+v, want the usage spread over the night", elsewhere)
	}

	// Claude Code worked here at 2:00: the usage follows it.
	working := night.Add(3*time.Hour + 5*time.Minute)
	local := segmentsOf(readings, &localActivity{answers: []answer{{at: working, usage: Tokens{Output: 500}}}}, morning, 5*time.Hour)
	if got := usedDuring(local, working.Add(-activityGap), working.Add(activityGap)); got != 3 {
		t.Fatalf("%v points used around the local work, want 3", got)
	}

	// Without transcripts, the usage is taken just before the second sample.
	unknown := segmentsOf(readings, nil, morning, 5*time.Hour)
	if got := usedDuring(unknown, morning.Add(-activityGap), morning); got != 3 {
		t.Fatalf("%v points used before the morning sample, want 3", got)
	}
}

func TestReportLearnsFromTheRecentHistoryOnly(t *testing.T) {
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	tracker := NewTracker(discardingPublisher{}, nil, "")
	tracker.now = func() time.Time { return now }
	tracker.account = Account{FiveHour: &domain.UsageWindow{UsedPercentage: 20, ResetsAt: now.Add(3 * time.Hour)}}
	// Weeks ago, forty points an hour from noon on; lately, ten points an
	// hour since 10:00. Only the recent history is learnt from.
	for day := 30; day > 9; day-- {
		noon := now.Add(-time.Duration(day) * 24 * time.Hour)
		tracker.history = append(tracker.history, Sample{At: noon})
		for minute := 5; minute <= 150; minute += 5 {
			tracker.history = append(tracker.history, Sample{At: noon.Add(time.Duration(minute) * time.Minute), FiveHour: float64(minute) * 40 / 60})
		}
	}
	for minute := 5; minute <= 120; minute += 5 {
		tracker.history = append(tracker.history, Sample{At: now.Add(time.Duration(minute-120) * time.Minute), FiveHour: float64(minute) * 10 / 60})
	}
	report, err := tracker.Report(WindowFiveHour)
	if err != nil {
		t.Fatal(err)
	}
	// Ten points an hour for the three hours left; the old habit would add
	// more than twenty.
	if report.Projection == nil || !near(report.Projection.PercentageAtReset, 50, 2) {
		t.Fatalf("projection = %+v, want 50%% at the reset", report.Projection)
	}
}

func TestReportLeavesOutTheShareOfTheWindowThatJustEnded(t *testing.T) {
	startsAt := time.Date(2026, 12, 16, 23, 0, 0, 0, time.UTC)
	now := startsAt.Add(12 * time.Minute)
	resetsAt := startsAt.Add(5 * time.Hour)
	tracker := NewTracker(discardingPublisher{}, nil, "")
	tracker.now = func() time.Time { return now }
	tracker.account = Account{FiveHour: &domain.UsageWindow{UsedPercentage: 2, ResetsAt: resetsAt}}
	// The window before ended full, and a session said so again a second
	// after the reset; ten points an hour since.
	for minute := 0; minute <= 300; minute += 5 {
		tracker.history = append(tracker.history, Sample{At: startsAt.Add(time.Duration(minute-300)*time.Minute + time.Second), FiveHour: float64(minute) / 3, FiveHourResetsAt: startsAt})
	}
	for minute := 1; minute <= 12; minute++ {
		tracker.history = append(tracker.history, Sample{At: startsAt.Add(time.Duration(minute) * time.Minute), FiveHour: float64(minute) / 6, FiveHourResetsAt: resetsAt})
	}
	report, err := tracker.Report(WindowFiveHour)
	if err != nil {
		t.Fatal(err)
	}
	if first := report.Points[0]; first.Percentage > 1 {
		t.Fatalf("the window starts at %v%%, the share of the one before", first.Percentage)
	}
	// The window before went at twenty points an hour.
	if report.Projection == nil || report.Projection.RatePerHour > 20 {
		t.Fatalf("projection = %+v, want at most 20 points an hour", report.Projection)
	}
}

func TestCostOfPricesTheCacheByItsLifetime(t *testing.T) {
	usage := Tokens{Input: 1_000_000, Output: 1_000_000, CacheCreation: 2_000_000, CacheRead: 1_000_000}
	cases := []struct {
		name            string
		model           string
		speed           string
		longCacheWrites int64
		want            float64
		priced          bool
	}{
		// 4 + 20 + 4×1.25 + 4×2 + 0.20
		{"opus five five, half the writes for an hour", "claude-opus-5-5", "standard", 1_000_000, 37.2, true},
		{"opus five six, priced as five five", "claude-opus-5-6", "standard", 1_000_000, 37.2, true},
		// 2 + 10 + 2×1.25×2 + 0.10
		{"sonnet five six, a cheaper cache read", "claude-sonnet-5-6", "standard", 0, 17.1, true},
		// 2 + 10 + 2×1.25×2 + 0.2
		{"sonnet five, the usual cache read", "claude-sonnet-5-20260101", "", 0, 17.2, true},
		{"fast mode costs twice", "claude-opus-5-5", "fast", 1_000_000, 74.4, true},
		{"an unknown model", "<synthetic>", "", 0, 0, false},
	}
	for _, each := range cases {
		t.Run(each.name, func(t *testing.T) {
			cost, priced := costOf(each.model, each.speed, usage, each.longCacheWrites)
			if priced != each.priced || math.Abs(cost-each.want) > 1e-9 {
				t.Fatalf("cost = %v, %v; want %v, %v", cost, priced, each.want, each.priced)
			}
		})
	}
}
