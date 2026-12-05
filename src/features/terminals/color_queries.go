package terminals

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Colors are the foreground and background of the terminals, as #rrggbb,
// which programs ask for to choose their own colors.
type Colors struct {
	Foreground string `json:"foreground"`
	Background string `json:"background"`
}

// defaultColors answer before the interface tells its theme.
var defaultColors = Colors{Foreground: "#e6e6e6", Background: "#16181d"}

// Color queries: OSC 10 asks for the foreground, OSC 11 the background.
const (
	foregroundQuery = 10
	backgroundQuery = 11
	// longestQuery is the length of "ESC ] 11 ; ? ESC \", the longest query,
	// less one: the part of a query a chunk can end with.
	longestQuery = 7
)

var (
	bell              = []byte{0x07}
	stringTerminator  = []byte{0x1b, '\\'}
	colorQueryOpeners = map[int][]byte{
		foregroundQuery: []byte("\x1b]10;?"),
		backgroundQuery: []byte("\x1b]11;?"),
	}
)

// colorAnswerer answers the color queries a program writes as soon as the
// output arrives. Answered by the view instead, the reply would come after
// a trip through the interface, often after the program stopped waiting
// for it: the shell would then print it, as ^[]11;rgb:1818/1818/1b1b^[\.
type colorAnswerer struct {
	mutex sync.Mutex
	// tail is the end of the previous chunk, which may hold the start of a
	// query.
	tail []byte
}

// answers returns the replies to the queries of the chunk, in order.
func (answerer *colorAnswerer) answers(chunk []byte, colors Colors) []byte {
	answerer.mutex.Lock()
	defer answerer.mutex.Unlock()
	data := append(append([]byte{}, answerer.tail...), chunk...)
	// A query is answered once: it must end inside the new chunk.
	answeredBefore := len(answerer.tail)
	var replies []byte
	for position := 0; position < len(data); {
		start := bytes.Index(data[position:], []byte("\x1b]1"))
		if start < 0 {
			break
		}
		start += position
		query, terminator, length := queryAt(data[start:])
		if length > 0 && start+length > answeredBefore {
			replies = append(replies, reply(query, colors, terminator)...)
		}
		position = start + max(length, 1)
	}
	if len(data) > longestQuery {
		data = data[len(data)-longestQuery:]
	}
	answerer.tail = append(answerer.tail[:0], data...)
	return replies
}

// queryAt reads a color query at the start of data: which one, the
// terminator to answer with, and its length; zero when there is none.
func queryAt(data []byte) (int, []byte, int) {
	for query, opener := range colorQueryOpeners {
		if !bytes.HasPrefix(data, opener) {
			continue
		}
		rest := data[len(opener):]
		switch {
		case bytes.HasPrefix(rest, bell):
			return query, bell, len(opener) + len(bell)
		case bytes.HasPrefix(rest, stringTerminator):
			return query, stringTerminator, len(opener) + len(stringTerminator)
		}
	}
	return 0, nil, 0
}

// reply is the answer of xterm: ESC ] 11 ; rgb:rrrr/gggg/bbbb, with the
// terminator of the query.
func reply(query int, colors Colors, terminator []byte) []byte {
	color := colors.Background
	if query == foregroundQuery {
		color = colors.Foreground
	}
	red, green, blue, ok := parseHexColor(color)
	if !ok {
		red, green, blue, _ = parseHexColor(defaultColors.Background)
		if query == foregroundQuery {
			red, green, blue, _ = parseHexColor(defaultColors.Foreground)
		}
	}
	answer := fmt.Sprintf("\x1b]%d;rgb:%02x%02x/%02x%02x/%02x%02x", query, red, red, green, green, blue, blue)
	return append([]byte(answer), terminator...)
}

// parseHexColor reads #rgb, #rrggbb or #rrggbbaa.
func parseHexColor(color string) (uint8, uint8, uint8, bool) {
	hex := strings.TrimPrefix(strings.TrimSpace(color), "#")
	if len(hex) == 3 {
		hex = string([]byte{hex[0], hex[0], hex[1], hex[1], hex[2], hex[2]})
	}
	if len(hex) != 6 && len(hex) != 8 {
		return 0, 0, 0, false
	}
	value, err := strconv.ParseUint(hex[:6], 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return uint8(value >> 16), uint8(value >> 8), uint8(value), true
}
