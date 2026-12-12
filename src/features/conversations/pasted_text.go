package conversations

import (
	"regexp"
	"strings"
)

// pastedTextOpening starts a text the user pasted: Claude Code puts marks
// around it, for the model to tell it from what the user typed.
var pastedTextOpening = regexp.MustCompile(`\n*<pasted_content id="([^"]*)">\n?`)

// withoutPasteMarks gives back a message as the user sent it, without the
// marks around its pasted texts. A mark never closed is left as it is.
func withoutPasteMarks(text string) string {
	var result strings.Builder
	for {
		opening := pastedTextOpening.FindStringSubmatchIndex(text)
		if opening == nil {
			break
		}
		closingMark := `</pasted_content id="` + text[opening[2]:opening[3]] + `">`
		pasted, after, closed := strings.Cut(text[opening[1]:], closingMark)
		if !closed {
			break
		}
		result.WriteString(text[:opening[0]])
		if result.Len() > 0 {
			result.WriteString("\n")
		}
		result.WriteString(strings.TrimSuffix(pasted, "\n"))
		text = after
	}
	result.WriteString(text)
	return strings.TrimSpace(result.String())
}
