package bots

import (
	"bufio"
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
	// first holds when the first message of each transcript was written, which
	// never changes.
	first map[string]time.Time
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

// firstOf is when the first message of a transcript was written; false when
// it holds none.
func (times *messageTimes) firstOf(path string) (time.Time, bool) {
	times.mutex.Lock()
	defer times.mutex.Unlock()
	if at, found := times.first[path]; found {
		return at, true
	}
	at := firstMessageTime(path)
	if at.IsZero() {
		return time.Time{}, false
	}
	if times.first == nil {
		times.first = map[string]time.Time{}
	}
	times.first[path] = at
	return at, true
}

// firstMessageTime reads a transcript until a dated message; it returns the
// zero time when there is none.
func firstMessageTime(path string) time.Time {
	file, err := os.Open(path)
	if err != nil {
		return time.Time{}
	}
	defer func() { _ = file.Close() }()
	reader := bufio.NewReader(io.LimitReader(file, maximumTailSize))
	for {
		content, err := reader.ReadBytes('\n')
		if at, found := messageTimeOf(content); found {
			return at
		}
		if err != nil {
			return time.Time{}
		}
	}
}

// messageTimeOf is when the message of a line was written; false when the
// line holds none.
func messageTimeOf(content []byte) (time.Time, bool) {
	var line transcriptLine
	if json.Unmarshal(content, &line) != nil || !messageTypes[line.Type] || line.IsMeta || line.Timestamp.IsZero() {
		return time.Time{}, false
	}
	return line.Timestamp, true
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
			if at, found := messageTimeOf(lines[position]); found {
				return at
			}
		}
		if start == 0 || length >= maximumTailSize {
			return time.Time{}
		}
	}
}
