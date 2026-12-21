package bots

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"sync"
	"time"
)

const (
	// firstTailSize is how much of the end of a transcript is read first to
	// find its last message; it doubles until one is found.
	firstTailSize = 64 * 1024
	// maximumTailSize bounds how far back the last message is looked for.
	maximumTailSize = 8 * 1024 * 1024
)

// messageTypes are the types of the lines that hold a message, in the
// transcripts of Claude Code, Pi and Codex.
var messageTypes = map[string]bool{"user": true, "assistant": true, "message": true, "response_item": true}

// transcriptLine is what a line of a transcript tells about when it was said.
type transcriptLine struct {
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	// IsMeta marks a message Claude Code wrote itself in the name of the user.
	IsMeta bool `json:"isMeta"`
}

// messageTimes remembers when the last message of each transcript was
// written, until the transcript changes. The zero value is ready to use.
type messageTimes struct {
	mutex sync.Mutex
	known map[string]messageTime
}

type messageTime struct {
	modifiedAt time.Time
	size       int64
	// at is the zero time when the transcript holds no dated message.
	at time.Time
}

// lastOf is when the last message of a transcript was written, else when the
// file was: agents also write there what they need to resume a conversation,
// which says nothing. It returns false without a file.
func (times *messageTimes) lastOf(path string) (time.Time, bool) {
	information, err := os.Stat(path)
	if err != nil {
		return time.Time{}, false
	}
	times.mutex.Lock()
	defer times.mutex.Unlock()
	known, found := times.known[path]
	if !found || !known.modifiedAt.Equal(information.ModTime()) || known.size != information.Size() {
		known = messageTime{modifiedAt: information.ModTime(), size: information.Size(), at: lastMessageTime(path, information.Size())}
		if times.known == nil {
			times.known = map[string]messageTime{}
		}
		times.known[path] = known
	}
	if known.at.IsZero() {
		return known.modifiedAt, true
	}
	return known.at, true
}

// lastMessageTime reads a transcript from its end until a dated message; it
// returns the zero time when there is none.
func lastMessageTime(path string, size int64) time.Time {
	file, err := os.Open(path)
	if err != nil {
		return time.Time{}
	}
	defer func() { _ = file.Close() }()
	for length := int64(firstTailSize); ; length *= 2 {
		start := max(size-length, 0)
		content, err := io.ReadAll(io.NewSectionReader(file, start, size-start))
		if err != nil {
			return time.Time{}
		}
		lines := bytes.Split(content, []byte("\n"))
		if start > 0 {
			// The first line is cut.
			lines = lines[1:]
		}
		for position := len(lines) - 1; position >= 0; position-- {
			var line transcriptLine
			if json.Unmarshal(lines[position], &line) == nil && messageTypes[line.Type] && !line.IsMeta && !line.Timestamp.IsZero() {
				return line.Timestamp
			}
		}
		if start == 0 || length >= maximumTailSize {
			return time.Time{}
		}
	}
}
