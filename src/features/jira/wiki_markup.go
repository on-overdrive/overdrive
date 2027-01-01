package jira

import (
	"fmt"
	"path"
	"regexp"
	"strings"
)

// Jira writes its texts in a markup of its own, the wiki markup, rather than
// in Markdown: h2. for a heading, *bold*, {code} and [label|address].
var (
	codeBlockPattern    = regexp.MustCompile(`(?s)\{code(?::([^}\n]*))?\}(.*?)\{code\}|\{noformat(?::[^}\n]*)?\}(.*?)\{noformat\}`)
	quoteBlockPattern   = regexp.MustCompile(`(?s)\{quote\}(.*?)\{quote\}`)
	panelTitlePattern   = regexp.MustCompile(`\{panel:(?:[^}\n]*\|)?title=([^|}\n]*)[^}\n]*\}`)
	ignoredMacroPattern = regexp.MustCompile(`\{(?:panel|color|anchor)(?::[^}\n]*)?\}`)
	monospacePattern    = regexp.MustCompile(`\{\{(.+?)\}\}`)
	wikiLinkPattern     = regexp.MustCompile(`\[([^\[\]\n]+)\]`)
	imagePattern        = regexp.MustCompile(`!(https?://[^\s!|]+|[^\s!|][^!|\n]*\.[A-Za-z0-9]{2,5})(?:\|[^!\n]*)?!`)
	addressPattern      = regexp.MustCompile(`https?://[^\s|\]{}<>]*[\w/=#&%-]`)
	lineBreakPattern    = regexp.MustCompile(`\\\\(?:[ \t]+|\n|$)`)
	escapePattern       = regexp.MustCompile(`\\([\\*_\-{}\[\]|!#+^~?().:&])`)
	// Jira Cloud wraps the marks that touch a word in braces.
	bracedBoldPattern = regexp.MustCompile(`\{\*\}([^\n]+?)\{\*\}`)
	bracedMarkPattern = regexp.MustCompile(`\{([_+-])\}`)
	boldPattern       = regexp.MustCompile(`(?:^|[^\w*])(\*([^\s*](?:[^*\n]*[^\s*])?)\*)(?:$|[^\w*])`)
	underlinePattern  = regexp.MustCompile(`(?:^|[^\w+])(\+([^\s+](?:[^+\n]*[^\s+])?)\+)(?:$|[^\w+])`)

	wikiHeadingPattern  = regexp.MustCompile(`^\s*h([1-6])\.\s+(.*)$`)
	wikiQuotePattern    = regexp.MustCompile(`^\s*bq\.\s+(.*)$`)
	wikiListPattern     = regexp.MustCompile(`^\s*([*#]+|-)\s+(.*)$`)
	wikiRulePattern     = regexp.MustCompile(`^\s*-{4,}\s*$`)
	cellBoundaryPattern = regexp.MustCompile(`\|\|?`)
	keptTextPattern     = regexp.MustCompile("\x00([0-9]+)\x00")
	blankLinesPattern   = regexp.MustCompile(`\n{3,}`)
)

// Signs of a text already written in Markdown, as some people and tools do,
// and of one that is wiki markup for sure. "## " only counts after a blank
// line: in wiki markup, it is an item nested in a numbered list.
var (
	markdownSignPattern = regexp.MustCompile("(?m)^\\s*```|\\*\\*[^*\\n]+\\*\\*|\\[[^\\]\\n]+\\]\\(https?://|(?:\\A|\\n[ \\t]*\\n)#{2,6} ")
	wikiSignPattern     = regexp.MustCompile(`(?m)^\s*h[1-6]\.\s|\{(?:code|noformat|quote|panel|color)[:}]|\{\{|\[[^\]\n|]+\|[^\]\n]+\]|^\s*\|\|`)
)

// listIndentation nests an item under a bulleted or a numbered one.
const listIndentation = "   "

// wikiConverter turns wiki markup into Markdown. What must not be read as
// markup, such as code and addresses, is kept aside meanwhile.
type wikiConverter struct {
	kept []string
}

// wikiToMarkdown converts a text of Jira to Markdown.
func wikiToMarkdown(source string) string {
	// The kept texts are marked with null characters.
	text := strings.NewReplacer("\r\n", "\n", "\x00", "").Replace(source)
	if markdownSignPattern.MatchString(text) && !wikiSignPattern.MatchString(text) {
		return strings.TrimSpace(text)
	}
	converter := &wikiConverter{}
	text = converter.blocks(converter.inline(converter.keepCode(text)))
	// Before the code is back: its blank lines are its own.
	text = blankLinesPattern.ReplaceAllString(text, "\n\n")
	return strings.TrimSpace(converter.restore(text))
}

// keep puts a text aside, and returns the mark that stands for it.
func (converter *wikiConverter) keep(text string) string {
	converter.kept = append(converter.kept, text)
	return fmt.Sprintf("\x00%d\x00", len(converter.kept)-1)
}

func (converter *wikiConverter) keepCode(text string) string {
	var builder strings.Builder
	cursor := 0
	for _, match := range codeBlockPattern.FindAllStringSubmatchIndex(text, -1) {
		before := text[cursor:match[0]]
		builder.WriteString(before)
		cursor = match[1]
		group := func(number int) string {
			if match[2*number] < 0 {
				return ""
			}
			return text[match[2*number]:match[2*number+1]]
		}
		code := group(2) + group(3)
		line := text[strings.LastIndex(text[:match[0]], "\n")+1 : match[0]]
		if strings.TrimSpace(line) != "" && !strings.Contains(strings.TrimSpace(code), "\n") {
			builder.WriteString(converter.keep(inlineCode(strings.TrimSpace(code))))
			continue
		}
		builder.WriteString("\n" + converter.keep(fencedCode(codeLanguage(group(1)), code)) + "\n")
	}
	builder.WriteString(text[cursor:])
	return builder.String()
}

// codeLanguage reads the language among the parameters of a code block, such
// as "java" or "title=Login.java|language=java".
func codeLanguage(parameters string) string {
	for _, parameter := range strings.Split(parameters, "|") {
		name, value, named := strings.Cut(parameter, "=")
		if !named {
			return strings.TrimSpace(name)
		}
		if name == "language" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func fencedCode(language string, code string) string {
	fence := "```"
	if strings.Contains(code, fence) {
		fence = "~~~"
	}
	return fence + language + "\n" + strings.Trim(code, "\n") + "\n" + fence
}

func inlineCode(code string) string {
	if strings.Contains(code, "`") {
		return "`` " + code + " ``"
	}
	return "`" + code + "`"
}

// inline converts what stands inside the lines: links, images and marks.
func (converter *wikiConverter) inline(text string) string {
	text = panelTitlePattern.ReplaceAllString(text, "\n*$1*\n")
	text = ignoredMacroPattern.ReplaceAllString(text, "")
	text = replaceGroups(monospacePattern, text, func(groups []string) string {
		return converter.keep(inlineCode(escapePattern.ReplaceAllString(groups[1], "$1")))
	})
	text = lineBreakPattern.ReplaceAllString(text, "\n")
	text = escapePattern.ReplaceAllStringFunc(text, func(escaped string) string {
		return converter.keep(escaped[1:])
	})
	text = replaceGroups(wikiLinkPattern, text, func(groups []string) string {
		return converter.link(groups[0], groups[1])
	})
	text = replaceGroups(imagePattern, text, func(groups []string) string {
		return converter.keep(imageName(groups[1]))
	})
	text = addressPattern.ReplaceAllStringFunc(text, converter.keep)
	text = replaceGroups(bracedBoldPattern, text, func(groups []string) string { return "**" + groups[1] + "**" })
	text = replaceGroups(bracedMarkPattern, text, func(groups []string) string {
		if groups[1] == "_" {
			return "*"
		}
		return ""
	})
	text = replaceMarks(boldPattern, text, "**")
	return replaceMarks(underlinePattern, text, "")
}

// link converts what stands between brackets: "address", "label|address",
// "~user" or "^attachment"; anything else is only text between brackets.
func (converter *wikiConverter) link(whole string, content string) string {
	parts := strings.Split(content, "|")
	label := strings.TrimSpace(parts[0])
	switch {
	case strings.HasPrefix(label, "~accountid:"):
		// Jira gives an identifier only, which says nothing to a reader.
		return converter.keep("@user")
	case strings.HasPrefix(label, "~"):
		return converter.keep("@" + label[1:])
	case strings.HasPrefix(label, "^"):
		return converter.keep(inlineCode(label[1:]))
	}
	target := label
	if len(parts) > 1 {
		target = strings.TrimSpace(parts[1])
	}
	target = converter.restore(target)
	switch {
	case strings.HasPrefix(target, "https://"), strings.HasPrefix(target, "http://"):
		return converter.keep(markdownLink(converter.restore(strings.Trim(label, "*")), target))
	case strings.HasPrefix(target, "mailto:"):
		address := strings.TrimPrefix(target, "mailto:")
		if len(parts) == 1 || label == address || label == target {
			return converter.keep(address)
		}
		return label + " (" + converter.keep(address) + ")"
	case len(parts) > 1:
		return label
	default:
		return whole
	}
}

func markdownLink(label string, address string) string {
	if label == "" || label == address {
		return address
	}
	return "[" + label + "](" + strings.NewReplacer(" ", "%20", "(", "%28", ")", "%29").Replace(address) + ")"
}

// imageName stands for an image: an attachment needs the credentials of Jira
// to show, so that only its name does.
func imageName(source string) string {
	if strings.HasPrefix(source, "http") {
		return markdownLink(path.Base(source), source)
	}
	return inlineCode(source)
}

// blocks converts what makes whole lines: headings, lists, tables and quotes.
func (converter *wikiConverter) blocks(text string) string {
	text = replaceGroups(quoteBlockPattern, text, func(groups []string) string {
		lines := strings.Split(strings.TrimSpace(converter.blocks(groups[1])), "\n")
		// Kept aside, so that its content is not converted again.
		return "\n\n" + converter.keep(converter.restore("> "+strings.Join(lines, "\n> "))) + "\n\n"
	})
	lines := strings.Split(text, "\n")
	converted := []string{}
	list := wikiList{}
	for index := 0; index < len(lines); index++ {
		line := lines[index]
		if strings.HasPrefix(strings.TrimSpace(line), "|") {
			rows, next := tableRows(lines, index)
			if len(rows) > 0 {
				list = wikiList{}
				converted = append(converted, "", markdownTable(rows), "")
				index = next - 1
				continue
			}
		}
		if match := wikiListPattern.FindStringSubmatch(line); match != nil {
			if !list.open() && len(converted) > 0 {
				converted = append(converted, "")
			}
			converted = append(converted, list.item(match[1], match[2]))
			continue
		}
		if match := wikiHeadingPattern.FindStringSubmatch(line); match != nil {
			converted = append(converted, "", strings.Repeat("#", int(match[1][0]-'0'))+" "+strings.TrimSpace(match[2]), "")
		} else if match := wikiQuotePattern.FindStringSubmatch(line); match != nil {
			converted = append(converted, "", "> "+match[1], "")
		} else if wikiRulePattern.MatchString(line) {
			converted = append(converted, "", "---", "")
		} else if converter.isKeptBlock(line) {
			// Code between two items does not end their list.
			converted = append(converted, "", line, "")
			continue
		} else if strings.TrimSpace(line) == "" {
			converted = append(converted, "")
			if next := index + 1; next < len(lines) && converter.isKeptBlock(lines[next]) {
				continue
			}
			if index > 0 && converter.isKeptBlock(lines[index-1]) {
				continue
			}
		} else if list.open() {
			// A line right after an item continues it.
			converted = append(converted, strings.Repeat(listIndentation, len(list.counts))+strings.TrimSpace(line))
			continue
		} else {
			converted = append(converted, line)
		}
		list = wikiList{}
	}
	return strings.Join(converted, "\n")
}

// isKeptBlock tells whether a line stands for a block of code or a quote.
func (converter *wikiConverter) isKeptBlock(line string) bool {
	match := keptTextPattern.FindStringSubmatch(line)
	return match != nil && match[0] == strings.TrimSpace(line) && strings.Contains(converter.restore(match[0]), "\n")
}

// wikiList numbers the items of a list, level by level.
type wikiList struct {
	markers string
	counts  []int
}

func (list *wikiList) open() bool {
	return len(list.counts) > 0
}

// item writes an item after its markers, such as "*" or "##": one per level.
func (list *wikiList) item(markers string, text string) string {
	shared := 0
	for shared < len(markers) && shared < len(list.markers) && markers[shared] == list.markers[shared] {
		shared++
	}
	counts := append([]int{}, list.counts[:shared]...)
	for len(counts) < len(markers) {
		counts = append(counts, 0)
	}
	counts[len(counts)-1]++
	list.markers, list.counts = markers, counts
	bullet := "-"
	if strings.HasSuffix(markers, "#") {
		bullet = fmt.Sprintf("%d.", counts[len(counts)-1])
	}
	return strings.Repeat(listIndentation, len(markers)-1) + bullet + " " + text
}

// tableRows reads the rows of a table from a line on, and the line after it.
// A cell may hold several lines: its row ends with the line ending in a pipe.
func tableRows(lines []string, start int) (rows []string, next int) {
	next = start
	for next < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[next]), "|") {
		row, end := strings.TrimSpace(lines[next]), next+1
		for (len(row) < 2 || !strings.HasSuffix(row, "|")) && end < len(lines) && strings.TrimSpace(lines[end]) != "" {
			row += " " + strings.TrimSpace(lines[end])
			end++
		}
		if len(row) < 2 || !strings.HasSuffix(row, "|") {
			break
		}
		rows = append(rows, row)
		next = end
	}
	return rows, next
}

// markdownTable writes the rows of a table. Markdown wants a header: it is
// empty when the first row is not one.
func markdownTable(rows []string) string {
	table := make([][]string, 0, len(rows)+1)
	for index, row := range rows {
		boundaries := cellBoundaryPattern.FindAllStringIndex(row, -1)
		cells, headers := []string{}, 0
		for position := 0; position+1 < len(boundaries); position++ {
			cell := strings.TrimSpace(row[boundaries[position][1]:boundaries[position+1][0]])
			if boundaries[position][1]-boundaries[position][0] == 2 {
				headers++
				if cell != "" && !strings.HasPrefix(cell, "**") {
					cell = "**" + cell + "**"
				}
			}
			cells = append(cells, cell)
		}
		if index == 0 {
			if headers == len(cells) {
				for position, cell := range cells {
					cells[position] = strings.TrimSuffix(strings.TrimPrefix(cell, "**"), "**")
				}
			} else {
				table = append(table, make([]string, len(cells)))
			}
		}
		table = append(table, cells)
	}
	return joinTable(table)
}

// joinTable writes rows of cells as a Markdown table, the first as its header.
func joinTable(table [][]string) string {
	columns := 0
	for _, cells := range table {
		columns = max(columns, len(cells))
	}
	lines := make([]string, 0, len(table)+1)
	for index, cells := range table {
		for len(cells) < columns {
			cells = append(cells, "")
		}
		lines = append(lines, "| "+strings.Join(cells, " | ")+" |")
		if index == 0 {
			lines = append(lines, "|"+strings.Repeat(" --- |", columns))
		}
	}
	return strings.Join(lines, "\n")
}

// restore puts the texts kept aside back in place.
func (converter *wikiConverter) restore(text string) string {
	lines := strings.Split(text, "\n")
	for index, line := range lines {
		inTable := strings.HasPrefix(line, "| ")
		quoted := strings.HasPrefix(line, "> ")
		lines[index] = replaceGroups(keptTextPattern, line, func(groups []string) string {
			number := 0
			_, _ = fmt.Sscan(groups[1], &number)
			if number >= len(converter.kept) {
				return ""
			}
			kept := converter.kept[number]
			if inTable {
				kept = strings.NewReplacer("|", `\|`, "\n", " ").Replace(kept)
			}
			if quoted {
				kept = strings.ReplaceAll(kept, "\n", "\n> ")
			}
			return kept
		})
	}
	return strings.Join(lines, "\n")
}

// replaceGroups replaces each match with what its groups give.
func replaceGroups(pattern *regexp.Regexp, text string, replace func(groups []string) string) string {
	return pattern.ReplaceAllStringFunc(text, func(match string) string {
		return replace(pattern.FindStringSubmatch(match))
	})
}

// replaceMarks replaces the marks around the text of the second group. The
// characters around the first one only bound it: two marks may share one.
func replaceMarks(pattern *regexp.Regexp, text string, mark string) string {
	lines := strings.Split(text, "\n")
	for index, line := range lines {
		var builder strings.Builder
		// The match starts from the character before, for its boundary.
		cursor, written := 0, 0
		for cursor < len(line) {
			match := pattern.FindStringSubmatchIndex(line[cursor:])
			if match == nil {
				break
			}
			builder.WriteString(line[written:cursor+match[2]] + mark + line[cursor+match[4]:cursor+match[5]] + mark)
			written = cursor + match[3]
			cursor = written
		}
		lines[index] = builder.String() + line[written:]
	}
	return strings.Join(lines, "\n")
}
