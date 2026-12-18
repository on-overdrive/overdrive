package bots

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	// titlesFileName keeps the title of each conversation, by terminal.
	titlesFileName = "conversations.json"
	// maximumTitle bounds a title, in characters.
	maximumTitle = 60
)

// FirstPrompts reads the first message of a conversation, to title it.
type FirstPrompts interface {
	FirstPrompt(providerIdentifier string, providerSessionIdentifier string) string
}

// titleOf makes a title of a text: its first line, cut short. The header
// of a message Overdrive sent, not the user, is no title.
func titleOf(text string) string {
	for _, line := range strings.Split(text, "\n") {
		line = strings.Join(strings.Fields(strings.TrimLeft(strings.TrimSpace(line), "#>*- ")), " ")
		if line == "" || isRelayHeader(line) {
			continue
		}
		if utf8.RuneCountInString(line) > maximumTitle {
			line = strings.TrimSpace(string([]rune(line)[:maximumTitle-1])) + "…"
		}
		return line
	}
	return ""
}

func (store store) titles(botID string) map[string]string {
	titles := map[string]string{}
	content, err := os.ReadFile(filepath.Join(store.folderOf(botID), titlesFileName))
	if err == nil {
		_ = json.Unmarshal(content, &titles)
	}
	return titles
}

// setTitle names a conversation, or forgets its name when title is empty.
func (service *Service) setTitle(botID string, terminalID string, title string) {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	titles := service.store.titles(botID)
	if title == "" {
		delete(titles, terminalID)
	} else {
		titles[terminalID] = title
	}
	content, err := json.MarshalIndent(titles, "", "  ")
	if err != nil {
		return
	}
	_ = writeFile(filepath.Join(service.store.folderOf(botID), titlesFileName), string(content))
}

// StartTitled opens a conversation with a bot from the prompt, under the
// title given rather than one made of the prompt.
func StartTitled(service *Service, botID string, prompt string, title string) (string, error) {
	terminalID, err := service.start(botID, "", strings.TrimSpace(prompt))
	if err == nil && title != "" {
		service.setTitle(botID, terminalID, titleOf(title))
	}
	return terminalID, err
}

// RenameConversation names a conversation with a bot. An empty title gives
// it back the name of its first message.
func (service *Service) RenameConversation(botID string, terminalID string, title string) error {
	bot, err := service.bot(botID)
	if err != nil {
		return err
	}
	if !domain.IsAgentTerminal(bot.TaskID, terminalID) {
		return failures.New(failures.KindInvalidInput, "this conversation belongs to another bot")
	}
	service.setTitle(botID, terminalID, titleOf(title))
	return nil
}

// isRelayHeader tells whether a line is the header of a message Overdrive
// sent to an agent, such as jobHeader.
func isRelayHeader(line string) bool {
	return strings.HasPrefix(line, "A message from ") && strings.Contains(line, "not from the user") && strings.HasSuffix(line, ":")
}
