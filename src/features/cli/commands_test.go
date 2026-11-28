package cli

import (
	"slices"
	"testing"
)

func TestParseWeekdays(t *testing.T) {
	cases := []struct {
		value    string
		expected []int
		valid    bool
	}{
		{"mon,thu", []int{1, 4}, true},
		{"Sun, sun", []int{0}, true},
		{"monday", nil, false},
		{"", nil, false},
	}
	for _, testCase := range cases {
		weekdays, err := parseWeekdays(testCase.value)
		if (err == nil) != testCase.valid || !slices.Equal(weekdays, testCase.expected) {
			t.Errorf("parseWeekdays(%q) = %v, %v", testCase.value, weekdays, err)
		}
	}
}

func TestMatchReference(t *testing.T) {
	type entry struct{ id, name string }
	entries := []entry{{"abcd-1", "fix"}, {"abcd-2", "docs"}, {"efgh-3", "fix"}}
	cases := map[string]string{
		"abcd-2": "abcd-2",
		"docs":   "abcd-2",
		"efgh":   "efgh-3",
		"abcd":   "", // two identifiers start with it
		"fix":    "", // two names
		"efg":    "", // too short a prefix
	}
	for reference, expected := range cases {
		found, err := matchReference("entry", reference, entries,
			func(candidate entry) string { return candidate.id },
			func(candidate entry) []string { return []string{candidate.name} })
		if found.id != expected || (err == nil) != (expected != "") {
			t.Errorf("matchReference(%q) = %v, %v", reference, found, err)
		}
	}
}

func TestOnlyCommandsLeaveTheWindowClosed(t *testing.T) {
	for argument, expected := range map[string]bool{
		"task": true, "worktree-hook": true, "help": true, "--help": true,
		"hook": false, "-psn_0_12345": false,
	} {
		if IsCommand(argument) != expected {
			t.Errorf("IsCommand(%q) = %v", argument, !expected)
		}
	}
}
