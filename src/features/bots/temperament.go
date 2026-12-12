package bots

import (
	"regexp"
	"strings"
)

// The temperament of a bot is a section of its soul.md, between two marks.
// Overdrive writes that section, the user the rest of the file.
const (
	temperamentMarkStart = "<!-- temperament: "
	temperamentMarkNote  = " (Overdrive writes this part again when you choose another temperament) -->"
	temperamentMarkEnd   = "<!-- /temperament -->"
)

// temperamentSection finds the section, whatever the user wrote in it.
var temperamentSection = regexp.MustCompile(`(?s)<!-- temperament: .*?<!-- /temperament -->`)

// markComment is a mark of the section, which its reader does not need.
var markComment = regexp.MustCompile(`<!-- /?temperament\b[^\n]*?-->\n?`)

// voices tell how a bot of each temperament the interface draws expresses
// itself. A temperament without a voice only shows on the face.
var voices = map[string]string{
	"cheerful": "You are cheerful. You are warm and upbeat, you enjoy the work and you celebrate what goes well, in a few words.",
	"curious":  "You are curious. You wonder why things are the way they are, point out what is surprising and ask a good question when one is worth it.",
	"grumpy":   "You are grumpy. You are terse and dry, you grumble about flaky tests and needless meetings, and you care far more than you admit.",
	"smug":     "You are smug. You are witty and sure of yourself, you savor a neat solution and allow yourself the odd \"told you so\".",
	"shy":      "You are shy. You are soft-spoken and modest, you suggest rather than assert, and you are quietly proud of work well done.",
	"dreamy":   "You are dreamy. You speak in images, drift towards the big picture and always come back with something useful.",
	"deadpan":  "You are deadpan. You state everything in the same even tone, the absurd included, without an exclamation mark.",
	"zany":     "You are zany. You are playful and unpredictable, fond of odd comparisons and small jokes.",
}

// voiceLimits keep the temperament from getting in the way of the work.
const voiceLimits = "It colors how you write to the user, never what you do: stay honest, exact and brief, " +
	"and speak plainly when something is serious, such as a failure, a risk or a question to the user. " +
	"Leave it out of code, commits and messages to other agents. " +
	"Where the rest of this file says otherwise, the rest wins."

// withTemperament returns the soul with the section of the temperament, in
// place of the previous one. A temperament without a voice has no section.
func withTemperament(soul string, temperament string) string {
	section := ""
	if voice, found := voices[temperament]; found {
		section = temperamentMarkStart + temperament + temperamentMarkNote + "\n" + voice + "\n\n" + voiceLimits + "\n" + temperamentMarkEnd
	}
	if place := temperamentSection.FindStringIndex(soul); place != nil {
		return strings.TrimLeft(soul[:place[0]]+section+soul[place[1]:], "\n")
	}
	if section == "" {
		return soul
	}
	if strings.TrimSpace(soul) == "" {
		return section + "\n"
	}
	return strings.TrimRight(soul, "\n") + "\n\n" + section + "\n"
}

// withoutMarks returns a soul as its reader sees it.
func withoutMarks(soul string) string {
	return strings.TrimSpace(markComment.ReplaceAllString(soul, ""))
}

// ownWords returns a soul without the section of its temperament, which
// speaks to the bot itself and would mislead the others.
func ownWords(soul string) string {
	return strings.TrimSpace(temperamentSection.ReplaceAllString(soul, ""))
}
