package usage

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

type memorySettings map[string]string

func (settings memorySettings) Get(key string) (string, bool, error) {
	value, found := settings[key]
	return value, found, nil
}

func (settings memorySettings) Set(key string, value string) error {
	settings[key] = value
	return nil
}

func writeDailyTranscript(t *testing.T, directory string, name string, content string) {
	t.Helper()
	project := filepath.Join(directory, "-work")
	if err := os.MkdirAll(project, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func transcriptLine(id string, at time.Time, model string) string {
	return `{"type":"assistant","timestamp":"` + at.UTC().Format(time.RFC3339) + `","requestId":"req_` + id + `","message":{"id":"msg_` + id + `","model":"` + model + `","usage":{"input_tokens":10,"output_tokens":20,"cache_creation_input_tokens":0,"cache_read_input_tokens":0}}}` + "\n"
}

func TestTokenHistoryAddsUpEachDayByModel(t *testing.T) {
	morning := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	content := transcriptLine("a", morning, "claude-opus-5-5") +
		transcriptLine("b", morning.Add(time.Hour), "claude-opus-5-5") +
		transcriptLine("c", morning.Add(time.Hour), "claude-haiku-5-5") +
		transcriptLine("d", morning.Add(24*time.Hour), "claude-opus-5-5")
	directory := t.TempDir()
	writeDailyTranscript(t, directory, "session.jsonl", content)
	tracker := NewTracker(discardingPublisher{}, memorySettings{}, directory)

	days := tracker.RefreshTokenHistory().Days

	if len(days) != 3 {
		t.Fatalf("days = %+v, want three", days)
	}
	first := days[1]
	if first.Day != "2026-12-01" || first.Model != "claude-opus-5-5" || first.Tokens.Total != 60 || first.Tokens.APICost <= 0 {
		t.Fatalf("first day of Opus = %+v", first)
	}
	if days[2].Day != "2026-12-02" {
		t.Fatalf("last day = %+v", days[2])
	}
}

func TestTokenHistoryKeepsTheDaysOfDeletedTranscripts(t *testing.T) {
	day := time.Date(2026, 11, 2, 9, 0, 0, 0, time.Local)
	directory := t.TempDir()
	writeDailyTranscript(t, directory, "old.jsonl", transcriptLine("a", day, "claude-opus-5-5"))
	settings := memorySettings{}
	tracker := NewTracker(discardingPublisher{}, settings, directory)
	tracker.now = func() time.Time { return day.Add(time.Hour) }
	tracker.RefreshTokenHistory()

	// Claude Code deletes the transcript; a later launch reads the settings.
	if err := os.RemoveAll(filepath.Join(directory, "-work")); err != nil {
		t.Fatal(err)
	}
	later := NewTracker(discardingPublisher{}, settings, directory)
	later.now = func() time.Time { return day.Add(40 * 24 * time.Hour) }
	days := later.RefreshTokenHistory().Days

	if len(days) != 1 || days[0].Day != "2026-11-02" || days[0].Tokens.Total != 30 {
		t.Fatalf("days = %+v, want the deleted day kept", days)
	}
}

func TestMergeDaysKeepsTheLargerCount(t *testing.T) {
	known := []DayUsage{{Day: "2026-12-01", Model: "m", Tokens: Tokens{Total: 50}}}
	read := []DayUsage{
		{Day: "2026-12-01", Model: "m", Tokens: Tokens{Total: 30}},
		{Day: "2026-11-30", Model: "m", Tokens: Tokens{Total: 10}},
	}
	merged := mergeDays(known, read)
	if len(merged) != 2 || merged[0].Day != "2026-11-30" || merged[1].Tokens.Total != 50 {
		t.Fatalf("merged = %+v", merged)
	}
	merged = mergeDays(merged, []DayUsage{{Day: "2026-12-01", Model: "m", Tokens: Tokens{Total: 80}}})
	if merged[1].Tokens.Total != 80 {
		t.Fatalf("merged = %+v, want the day read again to grow", merged)
	}
}
