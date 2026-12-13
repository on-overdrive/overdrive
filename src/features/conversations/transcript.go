package conversations

import (
	"bufio"
	"encoding/json"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
)

// maximumLineSize bounds a line of a transcript; tool outputs make long ones.
const maximumLineSize = 32 * 1024 * 1024

// maximumFieldLength bounds the input and output of a tool call sent to the
// interface, which shows only their beginning.
const maximumFieldLength = 6000

// builder assembles messages as the lines of a transcript arrive.
type builder struct {
	messages []Message
	tools    map[string]*ToolCall
	// reported are the calls whose output is the report of their subagent,
	// which a result recorded again must not replace.
	reported map[string]bool
	// queued are the messages waiting for the agent, the oldest first.
	queued []string
}

// enqueue records a message the user sent while the agent worked.
func (builder *builder) enqueue(text string) {
	if text != "" {
		builder.queued = append(builder.queued, text)
	}
}

// unqueue drops a queued message the agent took: the given one, or the
// oldest when the agent does not say which.
func (builder *builder) unqueue(text string) {
	for index, queued := range builder.queued {
		if text == "" || queued == text {
			builder.queued = append(builder.queued[:index], builder.queued[index+1:]...)
			return
		}
	}
}

// result returns the messages, followed by those still queued.
func (builder *builder) result() []Message {
	messages := builder.messages
	for index, text := range builder.queued {
		messages = append(messages, Message{ID: "queued-" + strconv.Itoa(index), Role: RoleQueued, Parts: []Part{{Kind: PartText, Text: withoutPasteMarks(text)}}})
	}
	return messages
}

func newBuilder() *builder {
	return &builder{tools: map[string]*ToolCall{}, reported: map[string]bool{}}
}

// add appends a part to the last message when both are the agent's: its
// texts, reasoning and tool calls make one message until the user speaks.
// Every message of the user or of the application stands alone.
func (builder *builder) add(role string, id string, time string, part Part) {
	last := len(builder.messages) - 1
	// The agent's parts gather until the user speaks; the parts of one
	// user message, such as its text and its images, stay together.
	if last < 0 || builder.messages[last].Role != role ||
		(role != RoleAssistant && builder.messages[last].ID != id) {
		builder.messages = append(builder.messages, Message{ID: id, Role: role, Time: time})
		last++
	}
	message := &builder.messages[last]
	message.Parts = append(message.Parts, part)
	if part.Tool != nil && part.Tool.ID != "" {
		builder.tools[part.Tool.ID] = message.Parts[len(message.Parts)-1].Tool
	}
}

// finish records what a tool returned.
func (builder *builder) finish(toolID string, output string, failed bool) {
	tool, found := builder.tools[toolID]
	if !found {
		return
	}
	if !builder.reported[toolID] {
		tool.Output = clip(strings.TrimSpace(output))
	}
	tool.Done = true
	tool.Failed = failed
}

// eachLine calls read for each line of a JSON Lines transcript, skipping the
// lines it cannot read.
func eachLine(reader io.Reader, read func(line []byte)) error {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), maximumLineSize)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) > 0 && line[0] == '{' {
			read(line)
		}
	}
	return scanner.Err()
}

// clip keeps the beginning of a long text, on a character boundary.
func clip(text string) string {
	return clipTo(text, maximumFieldLength)
}

// clipTo keeps the beginning of a text longer than a number of bytes.
func clipTo(text string, maximum int) string {
	if len(text) <= maximum {
		return text
	}
	cut := maximum
	for cut > 0 && !utf8.RuneStart(text[cut]) {
		cut--
	}
	return text[:cut] + "\n…"
}

// prettyJSON indents a JSON value for reading, or returns it as it is.
func prettyJSON(raw json.RawMessage) string {
	var value any
	if json.Unmarshal(raw, &value) != nil {
		return clip(string(raw))
	}
	if text, ok := value.(string); ok {
		return clip(text)
	}
	indented, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return clip(string(raw))
	}
	return clip(string(indented))
}

// firstLine is the first non-empty line of a text, shortened for a summary.
func firstLine(text string) string {
	const maximumSummaryLength = 160
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			if utf8.RuneCountInString(line) > maximumSummaryLength {
				runes := []rune(line)
				return string(runes[:maximumSummaryLength]) + "…"
			}
			return line
		}
	}
	return ""
}

// lineDiff writes a replacement as removed then added lines.
func lineDiff(before string, after string) string {
	var diff strings.Builder
	for _, line := range strings.Split(before, "\n") {
		if before != "" {
			diff.WriteString("-" + line + "\n")
		}
	}
	for _, line := range strings.Split(after, "\n") {
		if after != "" {
			diff.WriteString("+" + line + "\n")
		}
	}
	return clip(strings.TrimRight(diff.String(), "\n"))
}
