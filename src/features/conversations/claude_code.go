package conversations

import (
	"bytes"
	"encoding/json"
	"io"
	"regexp"
	"strconv"
	"strings"
)

type claudeLine struct {
	Type string `json:"type"`
	// Subtype tells the kind of a system line, such as "compact_boundary".
	Subtype     string `json:"subtype"`
	UUID        string `json:"uuid"`
	Timestamp   string `json:"timestamp"`
	IsSidechain bool   `json:"isSidechain"`
	IsMeta      bool   `json:"isMeta"`
	// IsCompactSummary marks the summary Claude Code writes when it compacts
	// the conversation, which its own view hides too.
	IsCompactSummary          bool `json:"isCompactSummary"`
	IsVisibleInTranscriptOnly bool `json:"isVisibleInTranscriptOnly"`
	// Operation and Content describe a change of the queue of messages
	// sent while the agent works.
	Operation  string          `json:"operation"`
	Content    json.RawMessage `json:"content"`
	Attachment *struct {
		Type        string          `json:"type"`
		Prompt      json.RawMessage `json:"prompt"`
		CommandMode string          `json:"commandMode"`
	} `json:"attachment"`
	Message *struct {
		Role    string          `json:"role"`
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

type claudeBlock struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	Thinking  string          `json:"thinking"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	Content   json.RawMessage `json:"content"`
	IsError   bool            `json:"is_error"`
	Source    *claudeSource   `json:"source"`
}

// claudeSource is the data of an image block.
type claudeSource struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type"`
	Data      string `json:"data"`
}

// claudeCommand reads a slash command Claude Code records as tags.
var claudeCommand = regexp.MustCompile(`(?s)<command-name>(.*?)</command-name>(?:.*?<command-args>(.*?)</command-args>)?`)

// claudeShellInput and claudeShellOutput read a command the user ran in
// shell mode, typed after a "!", and what it printed.
var (
	claudeShellInput  = regexp.MustCompile(`(?s)<bash-input>(.*?)</bash-input>`)
	claudeShellOutput = regexp.MustCompile(`(?s)<bash-stdout>(.*?)</bash-stdout>(?:<bash-stderr>(.*?)</bash-stderr>)?`)
)

// claudeTaskSummary reads the summary of a notification Claude Code gets
// when a background task ends.
var claudeTaskSummary = regexp.MustCompile(`(?s)<summary>(.*?)</summary>`)

// claudeModelSwitch reads what Claude Code prints once /model switched the
// model, such as "Set model to `Haiku 5.5`".
var claudeModelSwitch = regexp.MustCompile("^<local-command-stdout>Set model to `([^`]+)`")

// claudeModelCommand is the notice of a /model command given a model.
const claudeModelCommand = "/model "

// claudeModelID is the model a /model command switched to, as Claude Code
// takes it on its command line: the model the command named, or else the
// identifier of the name it shows, "Haiku 5.5" being claude-haiku-5-5.
func claudeModelID(builder *builder, model string) string {
	if last := len(builder.messages) - 1; last >= 0 && builder.messages[last].Role == RoleNotice {
		if named, found := strings.CutPrefix(builder.messages[last].Parts[0].Text, claudeModelCommand); found && strings.TrimSpace(named) != "" {
			return strings.TrimSpace(named)
		}
	}
	return "claude-" + strings.NewReplacer(" ", "-", ".", "-").Replace(strings.ToLower(model))
}

// claudeHiddenPrefixes start the user texts Claude Code writes for itself.
var claudeHiddenPrefixes = []string{"<local-command-", "<system-reminder>", "<command-message>", "Caveat:"}

// readClaudeCode turns a Claude Code transcript into messages. Subagent
// conversations, kept in the same file, and the summaries of compactions are
// left out.
func readClaudeCode(reader io.Reader) ([]Message, error) {
	builder := newBuilder()
	err := eachLine(reader, func(raw []byte) {
		var line claudeLine
		if json.Unmarshal(raw, &line) != nil || line.IsSidechain || line.IsCompactSummary || line.IsVisibleInTranscriptOnly {
			return
		}
		if line.IsMeta {
			// Among them, only the messages of other agents show.
			if line.Type == "user" && line.Message != nil {
				if text := queuedText(line.Message.Content); isAgentMessage(text) {
					readAgentMessage(builder, line, text)
				}
			}
			return
		}
		if line.Type == "system" && line.Subtype == "compact_boundary" {
			builder.add(RoleNotice, line.UUID, line.Timestamp, Part{Kind: PartText, Text: CompactedNotice})
			return
		}
		if readClaudeQueue(builder, line) || line.Message == nil {
			return
		}
		switch line.Type {
		case "user":
			readClaudeUser(builder, line)
		case "assistant":
			for _, block := range claudeBlocks(line.Message.Content) {
				switch block.Type {
				case "text":
					if text := strings.TrimSpace(block.Text); text != "" {
						builder.add(RoleAssistant, line.UUID, line.Timestamp, Part{Kind: PartText, Text: text})
					}
				case "thinking":
					if thinking := strings.TrimSpace(block.Thinking); thinking != "" {
						builder.add(RoleAssistant, line.UUID, line.Timestamp, Part{Kind: PartThinking, Text: thinking})
					}
				case "tool_use":
					builder.add(RoleAssistant, line.UUID, line.Timestamp, Part{Kind: PartTool, Tool: claudeTool(block)})
				}
			}
		}
	})
	return builder.result(), err
}

// readClaudeQueue follows the messages the user sent while the agent worked:
// queued, then taken in the middle of a turn, where they show as the user's,
// or at the end of it, when they come as an ordinary message.
func readClaudeQueue(builder *builder, line claudeLine) bool {
	switch line.Type {
	case "queue-operation":
		text := queuedText(line.Content)
		switch line.Operation {
		case "enqueue":
			// What the application or another agent tells the agent waits in the queue too; it shows
			// once the agent takes it.
			if !strings.HasPrefix(text, "<task-notification>") && !isAgentMessage(text) {
				builder.enqueue(text)
			}
		case "remove", "dequeue":
			if !strings.HasPrefix(text, "<task-notification>") && !isAgentMessage(text) {
				builder.unqueue(text)
			}
		case "popAll", "clear":
			builder.queued = nil
		}
		return true
	case "attachment":
		attachment := line.Attachment
		if attachment != nil && attachment.Type == "queued_command" && (attachment.CommandMode == "" || attachment.CommandMode == "prompt") {
			text := queuedText(attachment.Prompt)
			if isAgentMessage(text) {
				readAgentMessage(builder, line, text)
			} else if text != "" && !hasAnyPrefix(text, claudeHiddenPrefixes) {
				builder.add(RoleUser, line.UUID, line.Timestamp, Part{Kind: PartText, Text: withoutPasteMarks(text)})
			}
		}
		return true
	}
	return false
}

// queuedText reads a queued message, plain text or blocks of text.
func queuedText(content json.RawMessage) string {
	if len(content) == 0 {
		return ""
	}
	parts := []string{}
	for _, block := range claudeBlocks(content) {
		if block.Type == "text" {
			parts = append(parts, block.Text)
		}
	}
	return strings.TrimSpace(strings.Join(parts, "\n"))
}

func readClaudeUser(builder *builder, line claudeLine) {
	for index, block := range claudeBlocks(line.Message.Content) {
		switch block.Type {
		case "image":
			if block.Source != nil && block.Source.Type == "base64" {
				builder.add(RoleUser, line.UUID, line.Timestamp, Part{Kind: PartImage, Image: imageReference(line.UUID, index)})
			}
		case "tool_result":
			builder.finish(block.ToolUseID, claudeResultText(block.Content), block.IsError)
		case "text":
			text := strings.TrimSpace(block.Text)
			switch {
			case text == "":
			case strings.HasPrefix(text, "[Request interrupted"):
				builder.add(RoleNotice, line.UUID, line.Timestamp, Part{Kind: PartText, Text: "Interrupted"})
			case strings.HasPrefix(text, "<command-name>"):
				if match := claudeCommand.FindStringSubmatch(text); match != nil {
					command := strings.TrimSpace(match[1] + " " + strings.TrimSpace(match[2]))
					builder.add(RoleNotice, line.UUID, line.Timestamp, Part{Kind: PartText, Text: command})
				}
			case strings.HasPrefix(text, "<bash-input>"):
				if match := claudeShellInput.FindStringSubmatch(text); match != nil {
					builder.add(RoleUser, line.UUID, line.Timestamp, Part{Kind: PartText, Text: "!" + strings.TrimSpace(match[1])})
				}
			case strings.HasPrefix(text, "<bash-stdout>"):
				readClaudeShellOutput(builder, line, text)
			case strings.HasPrefix(text, "<task-notification>"):
				if match := claudeTaskSummary.FindStringSubmatch(text); match != nil {
					builder.add(RoleNotice, line.UUID, line.Timestamp, Part{Kind: PartText, Text: strings.TrimSpace(match[1])})
				}
			case isAgentMessage(text):
				readAgentMessage(builder, line, text)
			case claudeModelSwitch.MatchString(text):
				model := claudeModelSwitch.FindStringSubmatch(text)[1]
				part := Part{Kind: PartText, Text: "Model set to " + model, Model: model, ModelID: claudeModelID(builder, model)}
				builder.add(RoleNotice, line.UUID, line.Timestamp, part)
			case hasAnyPrefix(text, claudeHiddenPrefixes):
			default:
				builder.add(RoleUser, line.UUID, line.Timestamp, Part{Kind: PartText, Text: withoutPasteMarks(text)})
			}
		}
	}
}

// readClaudeShellOutput shows what a command the user ran in shell mode
// printed, as a call of the Bash tool for the command just before it.
func readClaudeShellOutput(builder *builder, line claudeLine, text string) {
	match := claudeShellOutput.FindStringSubmatch(text)
	if match == nil {
		return
	}
	command := ""
	if last := len(builder.messages) - 1; last >= 0 && builder.messages[last].Role == RoleUser {
		command = strings.TrimPrefix(builder.messages[last].Parts[0].Text, "!")
	}
	output := strings.TrimSpace(match[1] + "\n" + match[2])
	tool := &ToolCall{Name: "Bash", Summary: firstLine(command), Input: command, Output: clip(output), Done: true, Failed: strings.TrimSpace(match[2]) != ""}
	builder.add(RoleAssistant, line.UUID, line.Timestamp, Part{Kind: PartTool, Tool: tool})
}

// claudeBlocks reads content that is either a plain string or a list of blocks.
func claudeBlocks(content json.RawMessage) []claudeBlock {
	var text string
	if json.Unmarshal(content, &text) == nil {
		return []claudeBlock{{Type: "text", Text: text}}
	}
	var blocks []claudeBlock
	_ = json.Unmarshal(content, &blocks)
	return blocks
}

func claudeResultText(content json.RawMessage) string {
	var parts []string
	for _, block := range claudeBlocks(content) {
		if block.Type == "text" {
			parts = append(parts, block.Text)
		}
	}
	return strings.Join(parts, "\n")
}

func claudeTool(block claudeBlock) *ToolCall {
	var input map[string]any
	_ = json.Unmarshal(block.Input, &input)
	text := func(key string) string {
		value, _ := input[key].(string)
		return value
	}
	tool := &ToolCall{ID: block.ID, Name: block.Name, Input: prettyJSON(block.Input)}
	switch block.Name {
	case "Bash":
		tool.Summary = firstLine(text("command"))
	case "Read", "Write", "NotebookEdit":
		tool.Summary = text("file_path")
		if block.Name == "Write" {
			tool.Diff = lineDiff("", text("content"))
		}
	case "Edit":
		tool.Summary = text("file_path")
		tool.Diff = lineDiff(text("old_string"), text("new_string"))
	case "MultiEdit":
		tool.Summary = text("file_path")
		edits, _ := input["edits"].([]any)
		var diffs []string
		for _, edit := range edits {
			if fields, ok := edit.(map[string]any); ok {
				before, _ := fields["old_string"].(string)
				after, _ := fields["new_string"].(string)
				diffs = append(diffs, lineDiff(before, after))
			}
		}
		tool.Diff = clip(strings.Join(diffs, "\n@@\n"))
	case "Grep", "Glob":
		tool.Summary = text("pattern")
	case "WebFetch":
		tool.Summary = text("url")
	case "WebSearch":
		tool.Summary = text("query")
	case "Task", "Agent":
		tool.Summary = text("description")
		tool.Subagent = &Subagent{
			Type:        text("subagent_type"),
			Description: text("description"),
			Prompt:      clip(text("prompt")),
			Model:       text("model"),
		}
	default:
		for _, key := range []string{"description", "file_path", "path", "command", "query", "url"} {
			if value := text(key); value != "" {
				tool.Summary = firstLine(value)
				break
			}
		}
	}
	return tool
}

func hasAnyPrefix(text string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(text, prefix) {
			return true
		}
	}
	return false
}

// imageReference names an image block of a transcript line.
func imageReference(lineID string, blockIndex int) string {
	return lineID + "/" + strconv.Itoa(blockIndex)
}

// readClaudeImage finds an image a transcript refers to and returns it as a
// data URL.
func readClaudeImage(reader io.Reader, reference string) (string, bool, error) {
	lineID, indexText, found := strings.Cut(reference, "/")
	blockIndex, err := strconv.Atoi(indexText)
	if !found || err != nil || lineID == "" {
		return "", false, nil
	}
	image := ""
	err = eachLine(reader, func(raw []byte) {
		if image != "" || !bytes.Contains(raw, []byte(lineID)) {
			return
		}
		var line claudeLine
		if json.Unmarshal(raw, &line) != nil || line.UUID != lineID || line.Message == nil {
			return
		}
		blocks := claudeBlocks(line.Message.Content)
		if blockIndex >= len(blocks) || blocks[blockIndex].Source == nil {
			return
		}
		source := blocks[blockIndex].Source
		if source.Type == "base64" && strings.HasPrefix(source.MediaType, "image/") {
			image = "data:" + source.MediaType + ";base64," + source.Data
		}
	})
	return image, image != "", err
}
