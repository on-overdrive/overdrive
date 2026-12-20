package database

import "time"

// storedTimeLayout is RFC 3339 with every digit of the nanoseconds:
// time.RFC3339Nano drops the trailing zeros, and such texts do not sort.
const storedTimeLayout = "2006-01-02T15:04:05.000000000Z07:00"

// FormatTime stores times as RFC 3339 text in UTC, which sorts correctly.
func FormatTime(value time.Time) string {
	return value.UTC().Format(storedTimeLayout)
}

// ParseTime reads a time written by FormatTime; malformed text gives the zero
// time.
func ParseTime(value string) time.Time {
	parsed, _ := time.Parse(time.RFC3339Nano, value)
	return parsed
}
