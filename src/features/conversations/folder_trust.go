package conversations

import (
	"strings"
	"unicode"

	"github.com/overdrive-app/overdrive/src/shared/terminaltext"
)

// trustOption is the answer that trusts the folder in the question Claude Code
// asks the first time it starts there. Its spaces are left out, as the
// terminal may move the cursor instead of printing them.
const trustOption = "Yes,Itrustthisfolder"

// trustFooterLength is more than what the question prints below its answers,
// and less than what Claude Code prints once it is answered.
const trustFooterLength = 80

// asksForTrust reports whether an agent without a transcript yet asks whether
// to trust its folder. "No, exit" is selected there: the Enter that sends a
// message would stop the agent, and lose the message.
func (service *Service) asksForTrust(terminalID string) bool {
	output, _, err := service.terminals.Output(terminalID)
	if err != nil {
		return false
	}
	return endsWithTrustQuestion(output)
}

func endsWithTrustQuestion(output []byte) bool {
	shown := strings.Map(func(character rune) rune {
		if unicode.IsSpace(character) {
			return -1
		}
		return character
	}, terminaltext.Plain(output))
	position := strings.LastIndex(shown, trustOption)
	return position >= 0 && len([]rune(shown[position+len(trustOption):])) < trustFooterLength
}
