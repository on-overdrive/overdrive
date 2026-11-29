package assistant

import (
	"regexp"
	"strings"
)

// codeBlock matches a fenced block, whose fence starts its own line.
var codeBlock = regexp.MustCompile("(?ms)^```[^\n]*\n(.*?)^```[ \t]*$")

// parseAnswer separates the last code block of a reply, the proposed script,
// from the explanation around it.
func parseAnswer(reply string) Answer {
	reply = strings.TrimSpace(strings.ReplaceAll(reply, "\r\n", "\n"))
	blocks := codeBlock.FindAllStringSubmatchIndex(reply, -1)
	if len(blocks) == 0 {
		return Answer{Explanation: reply}
	}
	last := blocks[len(blocks)-1]
	explanation := strings.TrimSpace(reply[:last[0]]) + "\n\n" + strings.TrimSpace(reply[last[1]:])
	return Answer{
		Explanation: strings.TrimSpace(explanation),
		Script:      strings.TrimRight(reply[last[2]:last[3]], "\n"),
	}
}
