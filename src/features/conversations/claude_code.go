package conversations

import (
	"encoding/json"
	"io"
	"regexp"
	"strings"
)

type claudeLine struct {
	Type        string `json:"type"`
	UUID        string `json:"uuid"`
	Timestamp   string `json:"timestamp"`
	IsSidechain bool   `json:"isSidechain"`
	IsMeta      bool   `json:"isMeta"`
	Message     *struct {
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
}

// claudeCommand reads a slash command Claude Code records as tags.
var claudeCommand = regexp.MustCompile(`(?s)<command-name>(.*?)</command-name>(?:.*?<command-args>(.*?)</command-args>)?`)

// claudeHiddenPrefixes start the user texts Claude Code writes for itself.
var claudeHiddenPrefixes = []string{"<local-command-", "<system-reminder>", "<command-message>", "Caveat:"}

// readClaudeCode turns a Claude Code transcript into messages. Subagent
// conversations, kept in the same file, are left out.
func readClaudeCode(reader io.Reader) ([]Message, error) {
	builder := newBuilder()
	err := eachLine(reader, func(raw []byte) {
		var line claudeLine
		if json.Unmarshal(raw, &line) != nil || line.Message == nil || line.IsSidechain || line.IsMeta {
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
	return builder.messages, err
}

func readClaudeUser(builder *builder, line claudeLine) {
	for _, block := range claudeBlocks(line.Message.Content) {
		switch block.Type {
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
			case hasAnyPrefix(text, claudeHiddenPrefixes):
			default:
				builder.add(RoleUser, line.UUID, line.Timestamp, Part{Kind: PartText, Text: text})
			}
		}
	}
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
