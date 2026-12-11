package usage

import (
	"testing"
	"time"
)

func TestDollarsPerPercentLearnsThePriceOfAPercent(t *testing.T) {
	start := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	fiveHourReset := start.Add(5 * time.Hour)
	sevenDayReset := start.Add(3 * 24 * time.Hour)
	samples := []Sample{}
	answers := []answer{}
	// Ten minutes apart, each step costs a dollar and grows the 5-hour limit
	// by two points and the 7-day limit by half a point.
	for step := 0; step <= 10; step++ {
		at := start.Add(time.Duration(step) * 10 * time.Minute)
		samples = append(samples, Sample{
			At: at, FiveHour: float64(2 * step), SevenDay: float64(step) / 2,
			FiveHourResetsAt: fiveHourReset, SevenDayResetsAt: sevenDayReset,
		})
		if step > 0 {
			answers = append(answers, answer{at: at.Add(-time.Minute), cost: 1, priced: true})
		}
	}
	// A jump with no answer came from elsewhere, and a long pause hides who used it.
	last := samples[len(samples)-1]
	samples = append(samples,
		Sample{At: last.At.Add(5 * time.Minute), FiveHour: 40, SevenDay: 10, FiveHourResetsAt: fiveHourReset, SevenDayResetsAt: sevenDayReset},
		Sample{At: last.At.Add(2 * time.Hour), FiveHour: 60, SevenDay: 15, FiveHourResetsAt: fiveHourReset, SevenDayResetsAt: sevenDayReset},
	)
	answers = append(answers, answer{at: last.At.Add(time.Hour), cost: 5, priced: true})

	since := start.Add(-time.Hour)
	if got := dollarsPerPercent(samples, answers, WindowFiveHour, since); !near(got, 0.5, 1e-9) {
		t.Fatalf("5-hour price = %v, want 0.5 dollar a percent", got)
	}
	if got := dollarsPerPercent(samples, answers, WindowSevenDay, since); !near(got, 2, 1e-9) {
		t.Fatalf("7-day price = %v, want 2 dollars a percent", got)
	}
}

func TestDollarsPerPercentNeedsEnoughGrowth(t *testing.T) {
	start := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	reset := start.Add(5 * time.Hour)
	samples := []Sample{
		{At: start, FiveHour: 10, FiveHourResetsAt: reset},
		{At: start.Add(10 * time.Minute), FiveHour: 12, FiveHourResetsAt: reset},
	}
	answers := []answer{{at: start.Add(5 * time.Minute), cost: 1, priced: true}}
	if got := dollarsPerPercent(samples, answers, WindowFiveHour, start.Add(-time.Hour)); got != 0 {
		t.Fatalf("price from two points = %v, want unknown", got)
	}
	// A reset between two samples tells nothing of the growth.
	samples = append(samples, Sample{At: start.Add(20 * time.Minute), FiveHour: 30, FiveHourResetsAt: reset.Add(5 * time.Hour)})
	answers = append(answers, answer{at: start.Add(15 * time.Minute), cost: 1, priced: true})
	if got := dollarsPerPercent(samples, answers, WindowFiveHour, start.Add(-time.Hour)); got != 0 {
		t.Fatalf("price across a reset = %v, want unknown", got)
	}
}

func TestResumeShareIsUnknownWithoutHistory(t *testing.T) {
	tracker := NewTracker(nil, nil, t.TempDir())
	if share := tracker.ResumeShare("claude-opus-5-5", 200_000, false, true); share != nil {
		t.Fatalf("share without history = %+v", share)
	}
	if share := tracker.ResumeShare("unknown-model", 200_000, false, true); share != nil {
		t.Fatalf("share of an unpriced model = %+v", share)
	}
}

func TestResumeShareWeighsTheConversationAgainstTheLimits(t *testing.T) {
	directory := t.TempDir()
	start := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	reset := start.Add(4 * time.Hour)
	tracker := NewTracker(nil, nil, directory)
	tracker.now = func() time.Time { return start.Add(2 * time.Hour) }
	// Each answer writes 50 000 tokens of Opus 5.5, a dollar at the API
	// prices, while the 5-hour limit grows by one point: a dollar a percent.
	lines := []string{}
	for step := 0; step <= 10; step++ {
		at := start.Add(time.Duration(step) * 10 * time.Minute)
		tracker.history = append(tracker.history, Sample{At: at, FiveHour: float64(step), FiveHourResetsAt: reset})
		if step > 0 {
			lines = append(lines, `{"type":"assistant","timestamp":"`+at.Add(-time.Minute).Format(time.RFC3339)+
				`","requestId":"r`+string(rune('a'+step))+`","message":{"id":"m`+string(rune('a'+step))+
				`","model":"claude-opus-5-5","usage":{"output_tokens":50000}}}`)
		}
	}
	writeTranscript(t, directory, "project", "session", lines...)

	// Writing 100 000 tokens to the one hour cache costs 100 000 × 4 × 2 / 1M = 0.8 dollar.
	share := tracker.ResumeShare("claude-opus-5-5", 100_000, false, true)
	if share == nil || share.FiveHour == nil || share.SevenDay != nil {
		t.Fatalf("share = %+v, want the 5-hour limit only", share)
	}
	if !near(share.FiveHour.Percentage, 0.8, 1e-6) || share.FiveHour.UsedPercentage != 10 {
		t.Fatalf("5-hour share = %+v, want 0.8%% with 10%% used", share.FiveHour)
	}
	// A warm cache is read at a twentieth of the price: 100 000 × 0.2 / 1M.
	warm := tracker.ResumeShare("claude-opus-5-5", 100_000, true, true)
	if warm == nil || !near(warm.FiveHour.Percentage, 0.02, 1e-6) {
		t.Fatalf("warm share = %+v, want 0.02%%", warm)
	}
}
