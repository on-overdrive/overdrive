package database

import (
	"testing"
	"time"
)

func TestStoredTimesSortAsTheyFollow(t *testing.T) {
	start := time.Date(2026, time.December, 20, 8, 36, 24, 0, time.UTC)
	for _, test := range []struct {
		name           string
		earlier, later time.Duration
	}{
		{"a whole second", 0, time.Microsecond},
		{"a whole millisecond", 778 * time.Millisecond, 778*time.Millisecond + 62*time.Microsecond},
		{"a whole microsecond", time.Microsecond, time.Microsecond + time.Nanosecond},
	} {
		t.Run(test.name, func(t *testing.T) {
			earlier, later := FormatTime(start.Add(test.earlier)), FormatTime(start.Add(test.later))
			if earlier >= later {
				t.Errorf("%q does not sort before %q", earlier, later)
			}
			if read := ParseTime(later); !read.Equal(start.Add(test.later)) {
				t.Errorf("ParseTime(%q) = %v", later, read)
			}
		})
	}
}

func TestTimesStoredWithoutTrailingZerosAreStillRead(t *testing.T) {
	want := time.Date(2026, time.December, 20, 8, 36, 24, int(778*time.Millisecond), time.UTC)
	if read := ParseTime("2026-12-20T08:36:24.778Z"); !read.Equal(want) {
		t.Errorf("ParseTime = %v, want %v", read, want)
	}
}
