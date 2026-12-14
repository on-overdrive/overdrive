//go:build windows

package ports

import "testing"

func TestConsoleTextReadsWhatWindowsCommandsWrite(t *testing.T) {
	// The byte of "é" in the code pages 437 and 850 of consoles.
	if got := consoleText([]byte("arr\x82t")); got == "arr\x82t" {
		t.Errorf("consoleText() = %q, not decoded", got)
	}
	if got := consoleText([]byte("arrêté")); got != "arrêté" {
		t.Errorf("consoleText() = %q", got)
	}
}
