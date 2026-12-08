package conversations

import (
	"encoding/json"
	"io"
	"strconv"
	"strings"
)

type codexLine struct {
	Timestamp string          `json:"timestamp"`
	Type      string          `json:"type"`
	Payload   json.RawMessage `json:"payload"`
}

type codexItem struct {
	Type    string `json:"type"`
	ID      string `json:"id"`
	Role    string `json:"role"`
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Summary []struct {
		Text string `json:"text"`
	} `json:"summary"`
	Name      string          `json:"name"`
	Arguments string          `json:"arguments"`
	Input     string          `json:"input"`
	CallID    string          `json:"call_id"`
	Output    json.RawMessage `json:"output"`
	Action    json.RawMessage `json:"action"`
}

// readCodex turns a Codex rollout into messages, from its response items;
// the events of the same rollout repeat them.
func readCodex(reader io.Reader) ([]Message, error) {
	builder := newBuilder()
	counter := 0
	err := eachLine(reader, func(raw []byte) {
		var line codexLine
		if json.Unmarshal(raw, &line) != nil || line.Type != "response_item" {
			return
		}
		var item codexItem
		if json.Unmarshal(line.Payload, &item) != nil {
			return
		}
		counter++
		id := item.ID
		if id == "" {
			id = "item-" + strconv.Itoa(counter)
		}
		switch item.Type {
		case "message":
			for _, content := range item.Content {
				text := strings.TrimSpace(content.Text)
				// Codex gives the instructions and the environment as tagged user messages.
				if text == "" || strings.HasPrefix(text, "<") || strings.HasPrefix(text, "# AGENTS.md") {
					continue
				}
				role := RoleAssistant
				if item.Role == "user" {
					role = RoleUser
				}
				builder.add(role, id, line.Timestamp, Part{Kind: PartText, Text: text})
			}
		case "reasoning":
			var summary []string
			for _, part := range item.Summary {
				summary = append(summary, part.Text)
			}
			if text := strings.TrimSpace(strings.Join(summary, "\n\n")); text != "" {
				builder.add(RoleAssistant, id, line.Timestamp, Part{Kind: PartThinking, Text: text})
			}
		case "function_call", "custom_tool_call", "local_shell_call":
			builder.add(RoleAssistant, id, line.Timestamp, Part{Kind: PartTool, Tool: codexTool(item)})
		case "function_call_output", "custom_tool_call_output":
			output, failed := codexOutput(item.Output)
			builder.finish(item.CallID, output, failed)
		}
	})
	return builder.result(), err
}

func codexTool(item codexItem) *ToolCall {
	tool := &ToolCall{ID: item.CallID, Name: item.Name}
	if item.Type == "local_shell_call" {
		tool.Name = "shell"
		tool.Input = prettyJSON(item.Action)
		var action struct {
			Command []string `json:"command"`
		}
		_ = json.Unmarshal(item.Action, &action)
		tool.Summary = firstLine(shellCommand(action.Command))
		return tool
	}
	if item.Type == "custom_tool_call" {
		tool.Input = clip(item.Input)
		if item.Name == "apply_patch" {
			tool.Summary = patchedFiles(item.Input)
			tool.Diff = clip(item.Input)
		}
		return tool
	}
	tool.Input = prettyJSON(json.RawMessage(item.Arguments))
	var arguments struct {
		Command any    `json:"command"`
		Cmd     string `json:"cmd"`
		Input   string `json:"input"`
	}
	_ = json.Unmarshal([]byte(item.Arguments), &arguments)
	switch command := arguments.Command.(type) {
	case string:
		tool.Summary = firstLine(command)
	case []any:
		words := make([]string, 0, len(command))
		for _, word := range command {
			if text, ok := word.(string); ok {
				words = append(words, text)
			}
		}
		tool.Summary = firstLine(shellCommand(words))
	}
	if tool.Summary == "" && arguments.Cmd != "" {
		tool.Summary = firstLine(arguments.Cmd)
	}
	if item.Name == "apply_patch" && arguments.Input != "" {
		tool.Summary = patchedFiles(arguments.Input)
		tool.Diff = clip(arguments.Input)
	}
	return tool
}

// shellCommand shows a command; "bash -lc <script>" shows the script.
func shellCommand(words []string) string {
	if len(words) == 3 && (words[1] == "-lc" || words[1] == "-c") {
		return words[2]
	}
	return strings.Join(words, " ")
}

// patchedFiles lists the files an apply_patch call changes.
func patchedFiles(patch string) string {
	var files []string
	for _, line := range strings.Split(patch, "\n") {
		for _, prefix := range []string{"*** Update File: ", "*** Add File: ", "*** Delete File: "} {
			if name, found := strings.CutPrefix(line, prefix); found {
				files = append(files, strings.TrimSpace(name))
			}
		}
	}
	return strings.Join(files, ", ")
}

// codexOutput reads the output of a call: plain text, or a JSON document with
// the output and the exit code of a command.
func codexOutput(raw json.RawMessage) (string, bool) {
	var text string
	if json.Unmarshal(raw, &text) != nil {
		return string(raw), false
	}
	var structured struct {
		Output   *string `json:"output"`
		Metadata struct {
			ExitCode *int `json:"exit_code"`
		} `json:"metadata"`
	}
	if strings.HasPrefix(strings.TrimSpace(text), "{") && json.Unmarshal([]byte(text), &structured) == nil && structured.Output != nil {
		failed := structured.Metadata.ExitCode != nil && *structured.Metadata.ExitCode != 0
		return *structured.Output, failed
	}
	return text, false
}
