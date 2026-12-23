package workflows

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// withStageNames is an instruction as an agent reads it: the stages it
// mentions with an @ are quoted, as everywhere the agent reads of them.
func (workflow Workflow) withStageNames(text string) string {
	names := []string{}
	for _, stage := range workflow.Stages {
		names = append(names, strings.TrimSpace(stage.Name))
	}
	// “@Review code” mentions the stage “Review code” before “Review”.
	slices.SortFunc(names, func(first, second string) int { return len(second) - len(first) })

	var read strings.Builder
	previous := ' '
	for position := 0; position < len(text); {
		character, size := utf8.DecodeRuneInString(text[position:])
		if character == '@' && !isWord(previous) {
			if name, length := mentionedAt(text[position+size:], names); length > 0 {
				read.WriteString("“" + name + "”")
				position += size + length
				previous = '”'
				continue
			}
		}
		read.WriteString(text[position : position+size])
		position += size
		previous = character
	}
	return read.String()
}

func mentionedAt(text string, names []string) (string, int) {
	for _, name := range names {
		if name == "" || len(text) < len(name) || !strings.EqualFold(text[:len(name)], name) {
			continue
		}
		if after, _ := utf8.DecodeRuneInString(text[len(name):]); len(text) == len(name) || !isWord(after) {
			return name, len(name)
		}
	}
	return "", 0
}

func isWord(character rune) bool {
	return unicode.IsLetter(character) || unicode.IsNumber(character)
}
