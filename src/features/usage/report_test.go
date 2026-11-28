package usage

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestProjectFindsWhenTheLimitIsReached(t *testing.T) {
	start := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	reset := start.Add(5 * time.Hour)
	now := start.Add(2 * time.Hour)
	// Twenty points an hour: the limit falls three hours after the last sample.
	points := []point{{hours: 1, percentage: 20}, {hours: 1.5, percentage: 30}, {hours: 2, percentage: 40}}
	projection := project(points, start, reset, now)
	if projection == nil || projection.LimitAt == nil {
		t.Fatalf("projection = %+v, want a limit", projection)
	}
	if got := projection.LimitAt.Sub(start); got != 5*time.Hour && got.Round(time.Minute) != 5*time.Hour {
		t.Fatalf("limit at %v after the start, want 5h", got)
	}
	if projection.RatePerHour != 20 {
		t.Fatalf("rate = %v, want 20", projection.RatePerHour)
	}

	slow := project([]point{{hours: 1, percentage: 5}, {hours: 2, percentage: 10}}, start, reset, now)
	if slow.LimitAt != nil || slow.PercentageAtReset != 25 {
		t.Fatalf("slow projection = %+v, want 25%% at the reset", slow)
	}

	anchored := project([]point{{hours: 2.5, percentage: 50}}, start, reset, now)
	if anchored == nil || anchored.RatePerHour != 20 {
		t.Fatalf("one sample = %+v, want the start of the window as anchor", anchored)
	}
}

func TestAppendSampleSkipsRepeatsAndForgetsOldSamples(t *testing.T) {
	now := time.Now()
	samples, _ := appendSample(nil, Sample{At: now.Add(-9 * 24 * time.Hour), FiveHour: 1})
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
	tokens := countTokens(directory, since)
	if tokens.Output != 120 || tokens.Input != 20 || tokens.Total != 20+120+200+2000 {
		t.Fatalf("tokens = %+v", tokens)
	}
}
