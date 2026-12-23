package conversations

import (
	"os"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/terminaltext"
)

// trustOption is the answer that trusts the folder in the question Claude Code
// asks the first time it starts there, which newer versions word for the whole
// repository. Its spaces are left out, as the terminal may move the cursor
// instead of printing them.
var trustOption = regexp.MustCompile(`Yes,Itrustthis(folder|repository)`)

// menuArrow marks the selected answer.
const menuArrow = "❯"

// trustFooterLength is more than what the question prints below its answers,
// and less than what Claude Code prints once it is answered.
const trustFooterLength = 80

// asksForTrust reports whether an agent asks whether to trust its folder. "No,
// exit" is selected there: the Enter that sends a message would stop the
// agent. It asks when it starts, for a resumed conversation too, so an agent
// that wrote to its transcript since is past the question: what its terminal
// shows may then only quote it.
func (service *Service) asksForTrust(terminalID string, session domain.AgentSession, transcriptPath string) bool {
	if transcriptPath != "" {
		information, err := os.Stat(transcriptPath)
		if err != nil || information.ModTime().After(session.StartedAt) {
			return false
		}
	}
	output, _, err := service.terminals.Output(terminalID)
	if err != nil {
		return false
	}
	return endsWithTrustQuestion(output)
}

// TrustFolder answers the question of an agent about its folder: yes. It types
// only when the arrow is seen on one of the two answers, as Enter would stop
// the agent on the other one.
func (service *Service) TrustFolder(taskID string, terminalID string) error {
	if !domain.IsAgentTerminal(taskID, terminalID) {
		return failures.New(failures.KindInvalidInput, "this terminal runs no agent")
	}
	session, found, err := service.sessions.LatestSession(taskID, terminalID)
	if err != nil {
		return err
	}
	if !found || !service.asksForTrust(terminalID, session, service.transcripts.Transcript(session.ProviderIdentifier, session.ProviderSessionIdentifier)) {
		return failures.New(failures.KindConflict, "the agent no longer asks whether to trust its folder")
	}
	output, _, err := service.terminals.Output(terminalID)
	if err != nil {
		return err
	}
	switch _, selected, _ := lastCut(withoutSpaces(output), menuArrow); {
	case trustOption.MatchString(selected) && strings.HasPrefix(selected, "Yes,"):
	case strings.HasPrefix(selected, "No,exit"):
		if err := service.terminals.Write(terminalID, downKey); err != nil {
			return err
		}
		time.Sleep(submitDelay)
	default:
		return failures.New(failures.KindConflict, "answer this question in the terminal of the agent")
	}
	return service.terminals.Write(terminalID, enterKey)
}

// confirmHint ends the questions of Claude Code, whatever they ask.
const confirmHint = "entertoconfirm"

// asksToConfirm reports whether the terminal of an agent ends with a question
// to confirm, even one worded in a way Overdrive does not know.
func (service *Service) asksToConfirm(terminalID string) bool {
	output, _, err := service.terminals.Output(terminalID)
	if err != nil {
		return false
	}
	_, after, found := lastCut(strings.ToLower(withoutSpaces(output)), confirmHint)
	return found && len([]rune(after)) < trustFooterLength
}

// lastCut cuts a text around the last separator in it.
func lastCut(text string, separator string) (before string, after string, found bool) {
	position := strings.LastIndex(text, separator)
	if position < 0 {
		return text, "", false
	}
	return text[:position], text[position+len(separator):], true
}

func withoutSpaces(output []byte) string {
	return strings.Map(func(character rune) rune {
		if unicode.IsSpace(character) {
			return -1
		}
		return character
	}, terminaltext.Plain(output))
}

func endsWithTrustQuestion(output []byte) bool {
	shown := withoutSpaces(output)
	options := trustOption.FindAllStringIndex(shown, -1)
	if len(options) == 0 {
		return false
	}
	end := options[len(options)-1][1]
	return len([]rune(shown[end:])) < trustFooterLength
}
