package terminaltext

import "testing"

func TestPlain(t *testing.T) {
	cases := []struct {
		name   string
		output string
		want   string
	}{
		{"colors", "\x1b[31mError\x1b[0m: port in use\r\n", "Error: port in use"},
		{"title", "\x1b]0;mvn\x07Building\r\n", "Building"},
		{"title ended by a string terminator", "\x1b]2;mvn\x1b\\Building", "Building"},
		{"progress bar", "10%\r50%\r100%\r\ndone", "100%\ndone"},
		{"line ends the terminal doubled", "one\r\r\ntwo\r\r\n", "one\ntwo"},
		{"progress bar before doubled line ends", "10%\r100%\r\r\ndone", "100%\ndone"},
		{"backspace", "ab\bc", "ac"},
		{"character set", "\x1b(Bplain", "plain"},
		{"private mode", "\x1b[?25lhidden cursor\x1b[?25h", "hidden cursor"},
		{"unfinished sequence", "text\x1b[3", "text"},
		{"broken control sequence", "\x1b[3\nError: port in use", "Error: port in use"},
		{"unended title", "\x1b]0;mvn\r\nError: port in use\r\n", "Error: port in use"},
		{"unended title before a color", "\x1b]0;mvn\x1b[31mError\x1b[0m", "Error"},
		{"blank lines around", "\r\n\r\nfailed\r\n\r\n", "failed"},
		{"invalid UTF-8", "caf\xc3", "caf"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := Plain([]byte(testCase.output)); got != testCase.want {
				t.Fatalf("Plain() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestLastLines(t *testing.T) {
	cases := []struct {
		name          string
		text          string
		count         int
		maximumLength int
		want          string
	}{
		{"short", "one\ntwo", 5, 100, "one\ntwo"},
		{"too many lines", "one\ntwo\nthree", 2, 100, "two\nthree"},
		{"too long, cut at a line", "first line\nsecond\nthird", 10, 14, "second\nthird"},
		{"one long line", "abcdefgh", 10, 3, "fgh"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := LastLines(testCase.text, testCase.count, testCase.maximumLength); got != testCase.want {
				t.Fatalf("LastLines() = %q, want %q", got, testCase.want)
			}
		})
	}
}
