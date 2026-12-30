package terminalscreen

import (
	"slices"
	"testing"
)

func TestLines(t *testing.T) {
	cases := []struct {
		name   string
		output string
		want   []string
	}{
		{"colors and titles", "\x1b]0;title\x07\x1b[31mred\x1b[m\r\nplain", []string{"red", "plain"}},
		{"a line rewritten in place", "one\r\ntwo\r\n\x1b[2A\x1b[Knew", []string{"new", "two"}},
		{"only some characters changed", "Waiting (1s)\x1b[10G2", []string{"Waiting (2s)"}},
		{"a line moved to from below", "a\r\nb\r\nc\x1b[1G\x1b[2AA\x1b[1G\x1b[2BC", []string{"A", "b", "C"}},
		{"above the first line", "a\x1b[9A\rb", []string{"b"}},
		{"everything below erased", "a\r\nb\r\nc\x1b[1A\r\x1b[J", []string{"a", ""}},
		{"the screen cleared", "a\r\nb\x1b[2J\x1b[3J\x1b[Hc", []string{"c"}},
		{"the cursor saved", "ab\x1b7\r\n\x1b[r\x1b8c", []string{"abc"}},
		{"the start of a line erased", "abcd\x1b[2G\x1b[1K", []string{"  cd"}},
		{"wide characters", "你好\x1b[5G!", []string{"你好!"}},
		{"a link", "\x1b]8;id=a;https://example.com\x07here\x1b]8;;\x07", []string{"here"}},
		{"an unfinished sequence", "text\x1b[3", []string{"text"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := Lines([]byte(testCase.output)); !slices.Equal(got, testCase.want) {
				t.Fatalf("Lines() = %q, want %q", got, testCase.want)
			}
		})
	}
}
