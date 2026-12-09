package usage

import (
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

const samplePayload = `{
  "model": {"id": "claude-opus-5-5", "display_name": "Opus"},
  "cost": {"total_cost_usd": 0.42},
  "context_window": {"total_input_tokens": 15500, "context_window_size": 200000, "used_percentage": 8},
  "rate_limits": {
    "five_hour": {"used_percentage": 23.5, "resets_at": 2000},
    "seven_day": {"used_percentage": 41.2, "resets_at": 9000}
  }
}`

type discardingPublisher struct{}

func (discardingPublisher) Publish(string, any) {}

type recordingPublisher struct{ payloads []any }

func (publisher *recordingPublisher) Publish(_ string, payload any) {
	publisher.payloads = append(publisher.payloads, payload)
}

func TestParseAndFormatStatusLine(t *testing.T) {
	usage, err := ParseStatusLine("task", []byte(samplePayload), time.Unix(1000, 0))
	if err != nil {
		t.Fatal(err)
	}
	if *usage.ContextUsedPercentage != 8 || usage.ContextWindowSize != 200000 || usage.FiveHour.ResetsAt.Unix() != 2000 {
		t.Fatalf("usage = %+v", usage)
	}
	if line := FormatStatusLine(usage); line != "Opus · context 8% · 5h 24% · 7d 41%" {
		t.Fatalf("FormatStatusLine() = %q", line)
	}
}

func TestAutoCompactWindowIsFoundBackFromTheShare(t *testing.T) {
	share := func(value float64) *float64 { return &value }
	tests := []struct {
		name        string
		tokens      int
		percentage  *float64
		modelWindow int
		expected    int
	}{
		{"default window of a 1M model", 308_000, share(77), 1_000_000, 400_000},
		{"full window chosen with /autocompact", 500_000, share(52), 1_000_000, 950_000},
		{"never above the window of the model", 199_000, share(98), 200_000, 200_000},
		{"too early to tell", 30_000, share(8), 1_000_000, 0},
		{"no share", 30_000, nil, 1_000_000, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if window := autoCompactWindow(test.tokens, test.percentage, test.modelWindow); window != test.expected {
				t.Fatalf("autoCompactWindow() = %d, want %d", window, test.expected)
			}
		})
	}
}

func TestStatusLineWithoutRateLimits(t *testing.T) {
	usage, err := ParseStatusLine("task", []byte(`{"model":{"display_name":"Sonnet"},"context_window":{"used_percentage":null}}`), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if usage.FiveHour != nil || usage.ContextUsedPercentage != nil || FormatStatusLine(usage) != "Sonnet" {
		t.Fatalf("usage = %+v", usage)
	}
}

func TestSnapshotDropsWindowsPastTheirReset(t *testing.T) {
	tracker := NewTracker(discardingPublisher{}, nil, "")
	tracker.now = func() time.Time { return time.Unix(1000, 0) }
	tracker.RecordStatusLine("task", "task:agent", []byte(samplePayload))

	if snapshot := tracker.Snapshot(); snapshot.Account.FiveHour == nil || len(snapshot.Tasks) != 1 {
		t.Fatalf("snapshot = %+v", snapshot)
	}
	tracker.now = func() time.Time { return time.Unix(5000, 0) }
	snapshot := tracker.Snapshot()
	if snapshot.Account.FiveHour != nil || snapshot.Account.SevenDay == nil {
		t.Fatalf("snapshot after the five hour reset = %+v", snapshot.Account)
	}
}

func TestParseStatusLineReadsTheEffort(t *testing.T) {
	usage, err := ParseStatusLine("task", []byte(`{"model":{"display_name":"Opus"},"effort":{"level":"medium"}}`), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if usage.Model != "Opus" || usage.Effort != "medium" {
		t.Fatalf("unexpected model and effort: %q %q", usage.Model, usage.Effort)
	}
}

func TestALateSessionDoesNotTakeTheShareBack(t *testing.T) {
	publisher := &recordingPublisher{}
	tracker := NewTracker(publisher, nil, "")
	tracker.now = func() time.Time { return time.Unix(1000, 0) }
	tracker.RecordStatusLine("task", "fresh", []byte(samplePayload))
	tracker.now = func() time.Time { return time.Unix(1010, 0) }
	tracker.RecordStatusLine("task", "late", []byte(`{"rate_limits": {
	  "five_hour": {"used_percentage": 10, "resets_at": 2000},
	  "seven_day": {"used_percentage": 50, "resets_at": 500}
	}}`))
	tracker.RecordStatusLine("task", "older", []byte(`{"rate_limits": {"seven_day": {"used_percentage": 40, "resets_at": 9000}}}`))

	account := tracker.Snapshot().Account
	if account.FiveHour == nil || account.FiveHour.UsedPercentage != 23.5 || account.SevenDay.UsedPercentage != 41.2 {
		t.Fatalf("account = %+v %+v, want the fresh shares", account.FiveHour, account.SevenDay)
	}
	for _, sample := range tracker.history {
		if sample.FiveHour != 23.5 || sample.SevenDay != 41.2 {
			t.Fatalf("history holds %+v", sample)
		}
	}
	for _, payload := range publisher.payloads {
		usage := payload.(domain.AgentUsage)
		if usage.FiveHour.UsedPercentage != 23.5 || usage.SevenDay.UsedPercentage != 41.2 {
			t.Fatalf("%s published %+v %+v, want the fresh shares", usage.AgentID, usage.FiveHour, usage.SevenDay)
		}
	}
}
