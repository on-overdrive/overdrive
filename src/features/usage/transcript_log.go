package usage

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	// transcriptBufferSize is the first size of the buffer a line is read in.
	transcriptBufferSize = 64 * 1024
	// readTailSize is how much of the end of what was read is compared
	// to tell a transcript that grew from one written again.
	readTailSize = 256
	// unusedLogLifetime is how long a transcript nobody reads stays in memory,
	// longer than the time between two readings in the background.
	unusedLogLifetime = 6 * time.Hour
)

// transcriptEvent is what a line of a transcript tells about the usage. One of
// its parts is set.
type transcriptEvent struct {
	// answer is an answer of the model, and rebuild the one it paid for, if any.
	answer  *answer
	rebuild *cacheRebuild
	// title names a conversation.
	title *namedConversation
	// results are the tools whose results a message of the user carries.
	results []string
	// startsOver is set by a message the user wrote.
	startsOver bool
}

type namedConversation struct {
	conversation string
	title        conversationTitle
}

// transcriptLog holds the events of one transcript. Claude Code only adds
// lines to a transcript, so a later reading goes on from where the last ended.
type transcriptLog struct {
	file   string
	events []transcriptEvent
	stamp  transcriptStamp
	// offset is where the next reading starts, and tail what precedes it.
	offset int64
	tail   []byte
	// toolNames names each call of a tool.
	toolNames map[string]string
	follower  cacheFollower
	latestKey string
	usedAt    time.Time
}

// transcriptStamp tells whether a transcript changed since it was read.
type transcriptStamp struct {
	modifiedAt time.Time
	size       int64
}

func stampOf(information os.FileInfo) transcriptStamp {
	return transcriptStamp{modifiedAt: information.ModTime(), size: information.Size()}
}

func newTranscriptLog(file string) *transcriptLog {
	return &transcriptLog{file: file, toolNames: map[string]string{}}
}

// refresh reads the lines added since the last time, or the whole transcript
// when it was written again.
func (log *transcriptLog) refresh() {
	handle, err := os.Open(log.file)
	if err != nil {
		return
	}
	defer func() { _ = handle.Close() }()
	information, err := handle.Stat()
	if err != nil {
		return
	}
	stamp := stampOf(information)
	if log.stamp == stamp {
		return
	}
	if !log.continuedBy(handle) {
		*log = transcriptLog{file: log.file, usedAt: log.usedAt, toolNames: map[string]string{}}
	}
	if _, err := handle.Seek(log.offset, io.SeekStart); err != nil {
		return
	}
	log.readLines(handle)
	log.stamp = stamp
}

// continuedBy tells whether a file still holds what was read of it.
func (log *transcriptLog) continuedBy(handle io.ReaderAt) bool {
	found := make([]byte, len(log.tail))
	_, err := handle.ReadAt(found, log.offset-int64(len(log.tail)))
	return (err == nil || err == io.EOF) && bytes.Equal(found, log.tail)
}

func (log *transcriptLog) readLines(reader io.Reader) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, transcriptBufferSize), maximumTranscriptLine)
	// The lines keep their end, to tell one still being written.
	scanner.Split(func(data []byte, atEnd bool) (int, []byte, error) {
		if position := bytes.IndexByte(data, '\n'); position >= 0 {
			return position + 1, data[:position+1], nil
		}
		if atEnd && len(data) > 0 {
			return len(data), data, nil
		}
		return 0, nil, nil
	})
	for scanner.Scan() {
		line := scanner.Bytes()
		if line[len(line)-1] != '\n' && !json.Valid(line) {
			// The rest of the line comes later.
			return
		}
		log.readLine(line)
		log.offset += int64(len(line))
		log.tail = append(log.tail, line[max(0, len(line)-readTailSize):]...)
		log.tail = append([]byte(nil), log.tail[max(0, len(log.tail)-readTailSize):]...)
	}
}

// mentionsUsage tells, cheaply, whether a line may hold the usage of an
// answer, call a tool, carry a message of the user or name the conversation:
// the other lines are skipped.
func mentionsUsage(line []byte) bool {
	for _, mark := range []string{`"usage"`, `"tool_use"`, `"type":"user"`, `Title"`} {
		if bytes.Contains(line, []byte(mark)) {
			return true
		}
	}
	return false
}

func (log *transcriptLog) readLine(line []byte) {
	if !mentionsUsage(line) {
		return
	}
	var entry transcriptEntry
	if json.Unmarshal(line, &entry) != nil {
		return
	}
	switch entry.Type {
	case "ai-title", "custom-title":
		if title, named := titleOf(entry); named {
			log.events = append(log.events, transcriptEvent{title: &title})
		}
	case "user":
		results := log.resultsOf(entry)
		if startsOver := len(results) == 0 && !entry.IsMeta && len(entry.Message.Content) > 0; startsOver || len(results) > 0 {
			log.events = append(log.events, transcriptEvent{results: results, startsOver: startsOver})
		}
	case "assistant":
		for _, block := range blocksOf(entry.Message.Content) {
			if block.Type == "tool_use" && block.ID != "" {
				log.toolNames[block.ID] = block.Name
			}
		}
		if bytes.Contains(line, []byte(`"usage"`)) {
			log.recordAnswer(entry)
		}
	}
}

func (log *transcriptLog) recordAnswer(entry transcriptEntry) {
	each := answerOf(entry, log.file)
	key := entry.Message.ID + ":" + entry.RequestID
	if entry.Message.ID != "" {
		each.key = key
	}
	event := transcriptEvent{answer: &each}
	// The cache is followed from the start of the transcript: the answer
	// before a rebuild is often of an earlier day.
	if entry.Message.ID == "" || key != log.latestKey {
		if rebuild, rebuilt := log.follower.follow(each); rebuilt {
			event.rebuild = &rebuild
		}
	}
	log.latestKey = key
	log.events = append(log.events, event)
}

// resultsOf names the tools whose results a message of the user carries.
func (log *transcriptLog) resultsOf(entry transcriptEntry) []string {
	var results []string
	for _, block := range blocksOf(entry.Message.Content) {
		if block.Type == "tool_result" {
			results = append(results, log.toolNames[block.ToolUseID])
		}
	}
	return results
}

// titleOf reads the title a line gives a conversation, if any.
func titleOf(entry transcriptEntry) (namedConversation, bool) {
	title := conversationTitle{text: strings.TrimSpace(entry.AITitle)}
	if custom := strings.TrimSpace(entry.CustomTitle); custom != "" {
		title = conversationTitle{text: custom, custom: true}
	}
	return namedConversation{conversation: entry.SessionID, title: title}, entry.SessionID != "" && title.text != ""
}

// transcriptLogs keeps the transcripts read, so that only what Claude Code
// added to them is read again. The zero value is ready to use.
type transcriptLogs struct {
	mutex sync.Mutex
	known map[string]*transcriptLog
}

// addTo adds the events of transcripts to a reading.
func (logs *transcriptLogs) addTo(reading *transcriptReading, files []string) {
	logs.mutex.Lock()
	defer logs.mutex.Unlock()
	if logs.known == nil {
		logs.known = map[string]*transcriptLog{}
	}
	now := time.Now()
	for _, file := range files {
		log, found := logs.known[file]
		if !found {
			log = newTranscriptLog(file)
			logs.known[file] = log
		}
		log.usedAt = now
		log.refresh()
		reading.add(log)
	}
	for file, log := range logs.known {
		if now.Sub(log.usedAt) > unusedLogLifetime {
			delete(logs.known, file)
		}
	}
}
