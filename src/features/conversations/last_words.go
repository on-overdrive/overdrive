package conversations

import (
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
)

// LastWords is the last thing an agent said in its conversation.
type LastWords struct {
	// Supported is false for agents whose transcript cannot be read.
	Supported bool `json:"supported"`
	// Revision changes whenever the transcript does; passed back, it saves
	// sending what did not change.
	Revision string `json:"revision"`
	Changed  bool   `json:"changed"`
	// Text is empty while the agent said nothing.
	Text string `json:"text"`
	// ToolUnderWay tells that a tool the agent called has not returned: an
	// agent that waits for the user then may ask for a permission, which no
	// message can answer.
	ToolUnderWay bool `json:"toolUnderWay"`
}

// LastWords returns the last thing the first agent of a task said. When the
// transcript is at knownRevision, it says so without the text.
func (service *Service) LastWords(taskID string, knownRevision string) (LastWords, error) {
	conversation, err := service.Conversation(taskID, domain.AgentTerminalID(taskID), knownRevision)
	if err != nil {
		return LastWords{}, err
	}
	words := LastWords{Supported: conversation.Supported, Revision: conversation.Revision, Changed: conversation.Changed}
	if conversation.Changed {
		words.Text = lastWords(conversation.Messages)
		words.ToolUnderWay = hasToolUnderWay(conversation.Messages)
	}
	return words, nil
}

// lastWords leaves out what the agent said before its last tools: a turn is a
// single message, with all it told along the way.
func lastWords(messages []Message) string {
	texts := []string{}
	for position := len(messages) - 1; position >= 0 && len(texts) == 0; position-- {
		if messages[position].Role != RoleAssistant {
			continue
		}
		parts := messages[position].Parts
		for index := len(parts) - 1; index >= 0; index-- {
			if parts[index].Kind == PartText && parts[index].Text != "" {
				texts = append([]string{parts[index].Text}, texts...)
			} else if parts[index].Tool != nil && len(texts) > 0 {
				break
			}
		}
	}
	return strings.Join(texts, "\n\n")
}
