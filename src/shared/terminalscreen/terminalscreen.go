// Package terminalscreen rebuilds what a terminal shows from the output of its
// program. A program that draws an interface moves the cursor back over what it
// drew and rewrites only what changed: its output read from start to end still
// holds everything it erased since.
package terminalscreen

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/width"
)

const (
	escape    = 0x1b
	bell      = 0x07
	backspace = 0x08
	tabWidth  = 8
	// maximumMove bounds a move of the cursor: programs ask for a huge one to
	// reach an edge.
	maximumMove = 500
	// finalByteFirst and finalByteLast bound the byte that ends a control sequence.
	finalByteFirst = 0x40
	finalByteLast  = 0x7e
	// stringSequences open a sequence that runs until a string terminator.
	stringSequences = "]PX^_"
	// afterWideCharacter fills the second column of a wide character.
	afterWideCharacter = -1
)

type position struct {
	row    int
	column int
}

// screen is drawn without the size of the terminal, which is not known for one
// kept through a restart: its rows never scroll away, and its lines never wrap,
// as the interfaces of the agents end their lines themselves.
type screen struct {
	rows   [][]rune
	cursor position
	saved  position
}

// Lines returns the lines the terminal shows, those scrolled out above
// included, without the spaces that end them.
func Lines(output []byte) []string {
	drawn := &screen{}
	for index := 0; index < len(output); {
		character := output[index]
		switch {
		case character == escape:
			index += drawn.applySequence(output[index:])
			continue
		case character == '\n':
			drawn.cursor.row++
		case character == '\r':
			drawn.cursor.column = 0
		case character == backspace:
			drawn.cursor.column = max(drawn.cursor.column-1, 0)
		case character == '\t':
			drawn.cursor.column += tabWidth - drawn.cursor.column%tabWidth
		case character >= ' ' && character != 0x7f:
			decoded, size := utf8.DecodeRune(output[index:])
			if decoded != utf8.RuneError {
				drawn.write(decoded)
			}
			index += size
			continue
		}
		index++
	}
	return drawn.lines()
}

func (drawn *screen) lines() []string {
	lines := make([]string, len(drawn.rows))
	for index, row := range drawn.rows {
		var line strings.Builder
		for _, character := range row {
			if character != afterWideCharacter {
				line.WriteRune(character)
			}
		}
		lines[index] = strings.TrimRight(line.String(), " ")
	}
	return lines
}

func (drawn *screen) write(character rune) {
	drawn.put(character)
	switch width.LookupRune(character).Kind() {
	case width.EastAsianWide, width.EastAsianFullwidth:
		drawn.put(afterWideCharacter)
	}
}

func (drawn *screen) put(character rune) {
	for len(drawn.rows) <= drawn.cursor.row {
		drawn.rows = append(drawn.rows, nil)
	}
	row := drawn.rows[drawn.cursor.row]
	for len(row) <= drawn.cursor.column {
		row = append(row, ' ')
	}
	row[drawn.cursor.column] = character
	drawn.rows[drawn.cursor.row] = row
	drawn.cursor.column++
}

// applySequence applies the escape sequence output starts with, and returns
// its length.
func (drawn *screen) applySequence(output []byte) int {
	if len(output) < 2 {
		return len(output)
	}
	switch introducer := output[1]; {
	case introducer == '[':
		for index := 2; index < len(output); index++ {
			if output[index] >= finalByteFirst && output[index] <= finalByteLast {
				drawn.applyControl(string(output[2:index]), output[index])
				return index + 1
			}
			if output[index] < ' ' {
				return index
			}
		}
		return len(output)
	case strings.IndexByte(stringSequences, introducer) >= 0:
		return stringLength(output)
	case introducer == '7':
		drawn.saved = drawn.cursor
	case introducer == '8':
		drawn.cursor = drawn.saved
	case introducer >= ' ' && introducer <= '/':
		// Such as the choice of a character set, ESC ( B.
		return min(3, len(output))
	}
	return 2
}

// stringLength is the length of a sequence that runs until its terminator. An
// unended one never swallows the lines after it.
func stringLength(output []byte) int {
	for index := 2; index < len(output); index++ {
		switch {
		case output[index] == bell:
			return index + 1
		case output[index] == escape && index+1 < len(output) && output[index+1] == '\\':
			return index + 2
		case output[index] == '\n' || output[index] == escape:
			return index
		}
	}
	return len(output)
}

// applyControl applies a control sequence: the moves of the cursor and what
// erases. The others, such as colors, change no text.
func (drawn *screen) applyControl(parameters string, final byte) {
	numbers := strings.Split(parameters, ";")
	number := func(index int, fallback int) int {
		if index >= len(numbers) {
			return fallback
		}
		value, err := strconv.Atoi(numbers[index])
		if err != nil || value < 1 {
			return fallback
		}
		return min(value, maximumMove)
	}
	cursor := &drawn.cursor
	switch final {
	case 'A':
		cursor.row = max(cursor.row-number(0, 1), 0)
	case 'B':
		cursor.row += number(0, 1)
	case 'C':
		cursor.column += number(0, 1)
	case 'D':
		cursor.column = max(cursor.column-number(0, 1), 0)
	case 'E':
		*cursor = position{row: cursor.row + number(0, 1)}
	case 'F':
		*cursor = position{row: max(cursor.row-number(0, 1), 0)}
	case 'G':
		cursor.column = number(0, 1) - 1
	case 'd':
		cursor.row = number(0, 1) - 1
	case 'H', 'f':
		*cursor = position{row: number(0, 1) - 1, column: number(1, 1) - 1}
	case 'J':
		drawn.eraseScreen(number(0, 0))
	case 'K':
		drawn.eraseLine(number(0, 0))
	case 'h', 'l':
		// The alternate screen starts empty, and leaves nothing behind.
		if parameters == "?1049" {
			drawn.rows, drawn.cursor = nil, position{}
		}
	}
}

func (drawn *screen) eraseScreen(mode int) {
	switch mode {
	case 0:
		drawn.eraseLine(0)
		drawn.rows = drawn.rows[:min(drawn.cursor.row+1, len(drawn.rows))]
	case 1:
		for row := 0; row < min(drawn.cursor.row, len(drawn.rows)); row++ {
			drawn.rows[row] = nil
		}
		drawn.eraseLine(1)
	default:
		drawn.rows = nil
	}
}

func (drawn *screen) eraseLine(mode int) {
	if drawn.cursor.row >= len(drawn.rows) {
		return
	}
	row := drawn.rows[drawn.cursor.row]
	switch mode {
	case 0:
		drawn.rows[drawn.cursor.row] = row[:min(drawn.cursor.column, len(row))]
	case 1:
		for column := 0; column < min(drawn.cursor.column+1, len(row)); column++ {
			row[column] = ' '
		}
	default:
		drawn.rows[drawn.cursor.row] = nil
	}
}
