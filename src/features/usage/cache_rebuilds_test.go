package usage

import (
	"fmt"
	"math"
	"testing"
	"time"
)

const longWrites = true

func cachedLine(id string, at time.Time, model string, created int, read int, long bool) string {
	longTokens := 0
	if long {
		longTokens = created
	}
	return fmt.Sprintf(`{"type":"assistant","timestamp":"%s","sessionId":"session-1","requestId":"req_%s","message":{"id":"msg_%s","model":"%s","usage":{"input_tokens":0,"output_tokens":10,"cache_creation_input_tokens":%d,"cache_read_input_tokens":%d,"cache_creation":{"ephemeral_1h_input_tokens":%d}}}}`+"\n",
		at.UTC().Format(time.RFC3339), id, id, model, created, read, longTokens)
}

func TestCacheRebuilds(t *testing.T) {
	const opus, haiku = "claude-opus-5-5", "claude-haiku-5-5"
	start := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	first := cachedLine("a", start, opus, 100_000, 0, longWrites)
	tests := []struct {
		name  string
		next  string
		cause string
		total int64
	}{
		{"a warm cache", cachedLine("b", start.Add(30*time.Minute), opus, 1_000, 100_000, longWrites), "", 0},
		{"a cache of an hour expired", cachedLine("b", start.Add(2*time.Hour), opus, 101_000, 0, longWrites), CacheRebuildExpired, 100_000},
		{"a system prompt still cached", cachedLine("b", start.Add(2*time.Hour), opus, 81_000, 20_000, longWrites), CacheRebuildExpired, 80_000},
		{"another model", cachedLine("b", start.Add(time.Minute), haiku, 101_000, 0, longWrites), CacheRebuildModelChange, 100_000},
		{"a change of the tools", cachedLine("b", start.Add(time.Minute), opus, 101_000, 0, longWrites), CacheRebuildOther, 100_000},
		{"a compacted conversation", cachedLine("b", start.Add(time.Minute), opus, 20_000, 0, longWrites), "", 0},
		{"a large message", cachedLine("b", start.Add(time.Minute), opus, 90_000, 100_000, longWrites), "", 0},
		{"the same answer on two lines", first, "", 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := t.TempDir()
			writeDailyTranscript(t, directory, "session-1.jsonl", first+test.next)
			rebuilds := NewTracker(discardingPublisher{}, memorySettings{}, directory).RefreshTokenHistory().CacheRebuilds
			if test.cause == "" {
				if len(rebuilds) != 0 {
					t.Fatalf("rebuilds = %+v, want none", rebuilds)
				}
				return
			}
			if len(rebuilds) != 1 || rebuilds[0].Key != test.cause || rebuilds[0].Total != test.total || rebuilds[0].Calls != 1 {
				t.Fatalf("rebuilds = %+v, want %d tokens of %q", rebuilds, test.total, test.cause)
			}
		})
	}
}

func TestCacheRebuildCostsWhatReadingTheCacheWouldHaveSaved(t *testing.T) {
	start := time.Date(2026, 12, 1, 9, 0, 0, 0, time.Local)
	directory := t.TempDir()
	writeDailyTranscript(t, directory, "session-1.jsonl",
		cachedLine("a", start, "claude-opus-5-5", 1_000_000, 0, longWrites)+
			cachedLine("b", start.Add(2*time.Hour), "claude-opus-5-5", 1_000_000, 0, longWrites))
	rebuilds := NewTracker(discardingPublisher{}, memorySettings{}, directory).RefreshTokenHistory().CacheRebuilds
	// A million tokens written for an hour at twice $4, instead of read at $0.20.
	if len(rebuilds) != 1 || math.Abs(rebuilds[0].APICost-7.8) > 1e-9 {
		t.Fatalf("rebuilds = %+v, want $7.80", rebuilds)
	}
}

// The history reads only the days since the last reading: the answer before a
// pause of a night is of a day already read.
func TestCacheRebuildIsFoundAfterADayAlreadyRead(t *testing.T) {
	evening := time.Date(2026, 12, 1, 18, 0, 0, 0, time.Local)
	morning := evening.Add(15 * time.Hour)
	directory, settings := t.TempDir(), memorySettings{}
	tracker := NewTracker(discardingPublisher{}, settings, directory)
	content := cachedLine("a", evening, "claude-opus-5-5", 100_000, 0, longWrites)
	writeDailyTranscript(t, directory, "session-1.jsonl", content)
	tracker.now = func() time.Time { return morning.Add(-time.Hour) }
	tracker.RefreshTokenHistory()

	writeDailyTranscript(t, directory, "session-1.jsonl", content+cachedLine("b", morning, "claude-opus-5-5", 101_000, 0, longWrites))
	rebuilds := tracker.RefreshTokenHistory().CacheRebuilds

	if len(rebuilds) != 1 || rebuilds[0].Day != "2026-12-02" || rebuilds[0].Key != CacheRebuildExpired {
		t.Fatalf("rebuilds = %+v, want the one of the morning", rebuilds)
	}
}
