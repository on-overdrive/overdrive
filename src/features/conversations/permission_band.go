package conversations

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/terminalscreen"
)

const (
	// bandLinesRead is how far back from the end a band is looked for: the
	// reply of the agent goes on below it.
	bandLinesRead = 100
	// bandLines bounds the lines of a band, which wrap in a narrow terminal.
	bandLines = 8
	// bandFirstLine and bandLastLine draw the edge of a band.
	bandFirstLine = "╭ "
	bandLastLine  = "╰ "
	// controlKeyOffset turns a letter into the character its control key types.
	controlKeyOffset = 'a' - 1
)

// bandAnswer reads an answer of a band with its keys, "ctrl+x y always".
var bandAnswer = regexp.MustCompile(`^ctrl\+([a-z]) ([a-z0-9]) (\S.*)$`)

// permissionBandOf reads the permission Claude Code asks for over its prompt,
// without stopping there, such as a site its sandbox blocks:
//
//	╭ Allow api.github.com in the sandbox?
//	╰ ctrl+x y always · ctrl+x o this session · ctrl+x d deny
//
// No hook tells of it, and it is erased once answered: only the screen tells
// whether it is still asked.
func permissionBandOf(output []byte) *TerminalMenu {
	if !bytes.Contains(output, []byte("ctrl+")) || !bytes.Contains(output, []byte("╰")) {
		return nil
	}
	lines := terminalscreen.Lines(output)
	lines = lines[max(len(lines)-bandLinesRead, 0):]
	for index := len(lines) - 1; index >= 0; index-- {
		if !strings.HasPrefix(strings.TrimSpace(lines[index]), bandFirstLine) {
			continue
		}
		if band := readBand(lines[index:min(index+bandLines, len(lines))]); band != nil {
			return band
		}
	}
	return nil
}

// readBand reads the band that starts at the first line: the question, then
// the answers. What follows the answers, such as a link, is left out.
func readBand(lines []string) *TerminalMenu {
	question, answers := []string{}, []string{}
	for _, line := range lines {
		text := strings.TrimSpace(strings.ReplaceAll(line, "\u00a0", " "))
		if text == "" || menuSeparator.MatchString(text) {
			break
		}
		if strings.HasPrefix(text, bandLastLine) || len(answers) > 0 {
			answers = append(answers, strings.TrimSpace(strings.TrimPrefix(text, bandLastLine)))
			continue
		}
		question = append(question, strings.TrimSpace(strings.TrimLeft(text, "╭│")))
	}
	band := &TerminalMenu{Question: strings.Join(question, " "), AsksPermission: true}
	for _, answer := range strings.Split(strings.Join(answers, " "), " · ") {
		match := bandAnswer.FindStringSubmatch(strings.TrimSpace(answer))
		if match == nil {
			break
		}
		control := string(rune(match[1][0] - controlKeyOffset))
		band.Options = append(band.Options, TerminalMenuOption{Label: match[3], keys: control + match[2]})
	}
	if len(band.Options) < 2 {
		return nil
	}
	return band
}
