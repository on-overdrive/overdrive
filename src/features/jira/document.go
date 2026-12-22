package jira

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// documentNode is a node of the Atlassian document format, which some sites
// send in place of wiki markup.
type documentNode struct {
	Type       string         `json:"type"`
	Text       string         `json:"text"`
	Attributes map[string]any `json:"attrs"`
	Marks      []documentMark `json:"marks"`
	Content    []documentNode `json:"content"`
}

type documentMark struct {
	Type       string         `json:"type"`
	Attributes map[string]any `json:"attrs"`
}

// markdownOf reads a text of an issue as Markdown: wiki markup in the REST
// API version 2, or a document of the Atlassian format.
func markdownOf(raw json.RawMessage) string {
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return wikiToMarkdown(text)
	}
	var document documentNode
	if json.Unmarshal(raw, &document) != nil {
		return ""
	}
	return strings.TrimSpace(document.blocks())
}

func (node documentNode) attribute(name string) string {
	value, _ := node.Attributes[name].(string)
	return value
}

// blocks writes the children of a node, a blank line apart.
func (node documentNode) blocks() string {
	blocks := []string{}
	for _, child := range node.Content {
		if block := child.block(); strings.TrimSpace(block) != "" {
			blocks = append(blocks, block)
		}
	}
	return strings.Join(blocks, "\n\n")
}

func (node documentNode) block() string {
	switch node.Type {
	case "paragraph", "taskItem", "decisionItem":
		return node.inline()
	case "heading":
		level, _ := node.Attributes["level"].(float64)
		return strings.Repeat("#", min(max(int(level), 1), 6)) + " " + node.inline()
	case "bulletList", "orderedList", "taskList", "decisionList":
		return node.list()
	case "codeBlock":
		var code strings.Builder
		for _, child := range node.Content {
			code.WriteString(child.Text)
		}
		return fencedCode(node.attribute("language"), code.String())
	case "blockquote", "panel":
		return "> " + strings.ReplaceAll(node.blocks(), "\n", "\n> ")
	case "expand", "nestedExpand":
		if title := node.attribute("title"); title != "" {
			return "**" + title + "**\n\n" + node.blocks()
		}
		return node.blocks()
	case "rule":
		return "---"
	case "table":
		return node.table()
	}
	if len(node.Content) > 0 {
		return node.blocks()
	}
	return node.inlineNode()
}

// list writes the items of a list, their own blocks indented under them.
func (node documentNode) list() string {
	number := 1
	if order, ok := node.Attributes["order"].(float64); ok {
		number = int(order)
	}
	items := []string{}
	for _, item := range node.Content {
		if item.Type == "taskList" {
			items = append(items, listIndentation+strings.ReplaceAll(item.list(), "\n", "\n"+listIndentation))
			continue
		}
		marker, text := "- ", ""
		switch {
		case item.Type == "taskItem" && item.attribute("state") == "DONE":
			marker, text = "- ☑ ", item.inline()
		case item.Type == "taskItem":
			marker, text = "- ☐ ", item.inline()
		case item.Type == "decisionItem":
			text = item.inline()
		default:
			if node.Type == "orderedList" {
				marker = fmt.Sprintf("%d. ", number)
				number++
			}
			parts := []string{}
			for _, child := range item.Content {
				parts = append(parts, child.block())
			}
			text = strings.Join(parts, "\n")
		}
		items = append(items, marker+strings.ReplaceAll(text, "\n", "\n"+listIndentation))
	}
	return strings.Join(items, "\n")
}

func (node documentNode) table() string {
	table := [][]string{}
	for index, row := range node.Content {
		cells, headers := []string{}, 0
		for _, cell := range row.Content {
			if cell.Type == "tableHeader" {
				headers++
			}
			text := strings.Join(strings.Fields(cell.blocks()), " ")
			cells = append(cells, strings.ReplaceAll(text, "|", `\|`))
		}
		if index == 0 && headers < len(cells) {
			table = append(table, make([]string, len(cells)))
		}
		table = append(table, cells)
	}
	return joinTable(table)
}

func (node documentNode) inline() string {
	var builder strings.Builder
	for _, child := range node.Content {
		builder.WriteString(child.inlineNode())
	}
	return builder.String()
}

func (node documentNode) inlineNode() string {
	switch node.Type {
	case "text":
		return node.markedText()
	case "hardBreak":
		return "\n"
	case "mention", "status":
		return node.attribute("text")
	case "emoji":
		if text := node.attribute("text"); text != "" {
			return text
		}
		return node.attribute("shortName")
	case "date":
		var milliseconds int64
		if _, err := fmt.Sscan(node.attribute("timestamp"), &milliseconds); err != nil {
			return ""
		}
		return time.UnixMilli(milliseconds).UTC().Format(time.DateOnly)
	case "inlineCard", "blockCard", "embedCard":
		return node.attribute("url")
	case "media", "mediaInline":
		if name := node.attribute("alt"); name != "" {
			return inlineCode(name)
		}
		return ""
	}
	return node.inline()
}

// markedText writes a text with its marks, the spaces at its ends outside of
// them: Markdown reads no mark next to a space.
func (node documentNode) markedText() string {
	text := strings.TrimSpace(node.Text)
	if text == "" {
		return node.Text
	}
	start := strings.Index(node.Text, text)
	before, after := node.Text[:start], node.Text[start+len(text):]
	marks := map[string]documentMark{}
	for _, mark := range node.Marks {
		marks[mark.Type] = mark
	}
	if _, found := marks["code"]; found {
		text = inlineCode(text)
	}
	if link, found := marks["link"]; found {
		if address, _ := link.Attributes["href"].(string); strings.HasPrefix(address, "http") {
			text = markdownLink(text, address)
		}
	}
	for _, style := range []struct{ mark, sign string }{{"strike", "~~"}, {"em", "_"}, {"strong", "**"}} {
		if _, found := marks[style.mark]; found {
			text = style.sign + text + style.sign
		}
	}
	return before + text + after
}
