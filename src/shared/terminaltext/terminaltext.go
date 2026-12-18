// Package terminaltext turns what a program printed in a terminal into plain
// text a person or an agent can read.
package terminaltext

import (
	"strings"
	"unicode/utf8"
)

const (
	escape            = 0x1b
	bell              = 0x07
	backspace         = 0x08
	controlSequence   = '['
	operatingSystem   = ']'
	stringTerminator  = '\\'
	finalByteMinimum  = 0x40
	finalByteMaximum  = 0x7e
	intermediateFirst = 0x20
	intermediateLast  = 0x2f
)

// stringSequences open a sequence that runs until a string terminator: device
// control, start of string, privacy message and application program command.
const stringSequences = "PX^_"

// Plain removes the escape sequences and the control characters from the
// output of a terminal. A carriage return starts its line again, as a
// progress bar redraws it, so only the last state of such a line stays;
// carriage returns before a line feed only end the line, as the terminal
// turns the "\r\n" a program writes into "\r\r\n".
func Plain(data []byte) string {
	text := strings.ToValidUTF8(string(data), "")
	var lines []string
	var line []rune
	for index := 0; index < len(text); {
		character, size := utf8.DecodeRuneInString(text[index:])
		switch {
		case character == escape:
			index += sequenceLength(text[index:])
			continue
		case character == '\n':
			lines = append(lines, strings.TrimRight(string(line), " "))
			line = line[:0]
		case character == '\r':
			if !strings.HasPrefix(strings.TrimLeft(text[index+size:], "\r"), "\n") {
				line = line[:0]
			}
		case character == backspace:
			if len(line) > 0 {
				line = line[:len(line)-1]
			}
		case character == '\t' || character >= ' ' && character != 0x7f:
			line = append(line, character)
		}
		index += size
	}
	lines = append(lines, strings.TrimRight(string(line), " "))
	return strings.Trim(strings.Join(lines, "\n"), "\n")
}

// sequenceLength is the length of the escape sequence text starts with,
// counting an unfinished one to the end.
func sequenceLength(text string) int {
	if len(text) < 2 {
		return len(text)
	}
	switch introducer := text[1]; {
	case introducer == controlSequence:
		for index := 2; index < len(text); index++ {
			if text[index] >= finalByteMinimum && text[index] <= finalByteMaximum {
				return index + 1
			}
			// A byte that no sequence holds ends a broken one, as a
			// terminal drops it, and stays as text.
			if text[index] < intermediateFirst || text[index] > finalByteMaximum {
				return index
			}
		}
		return len(text)
	case introducer == operatingSystem || strings.IndexByte(stringSequences, introducer) >= 0:
		for index := 2; index < len(text); index++ {
			if text[index] == bell && introducer == operatingSystem {
				return index + 1
			}
			if text[index] == escape && index+1 < len(text) && text[index+1] == stringTerminator {
				return index + 2
			}
			// An unended string never swallows the lines after it.
			if text[index] == '\n' || text[index] == escape {
				return index
			}
		}
		return len(text)
	case introducer >= intermediateFirst && introducer <= intermediateLast:
		// Such as the choice of a character set, ESC ( B.
		return min(3, len(text))
	default:
		return 2
	}
}

// LastLines keeps the last lines of text, at most count of them and at most
// maximumLength bytes, cut at the start of a line where it can be.
func LastLines(text string, count int, maximumLength int) string {
	lines := strings.Split(text, "\n")
	if len(lines) > count {
		lines = lines[len(lines)-count:]
	}
	tail := strings.Join(lines, "\n")
	if len(tail) <= maximumLength {
		return tail
	}
	tail = tail[len(tail)-maximumLength:]
	if newline := strings.IndexByte(tail, '\n'); newline >= 0 && newline < len(tail)-1 {
		tail = tail[newline+1:]
	}
	return strings.ToValidUTF8(tail, "")
}
