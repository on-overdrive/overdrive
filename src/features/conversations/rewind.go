package conversations

import (
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// pickerProvider is the agent whose /resume and /rewind the chat shows.
const pickerProvider = "claude-code"

const (
	// maximumPastConversations bounds the conversations /resume offers.
	maximumPastConversations = 20
	// firstMessageWindow is how much of a transcript is read for its first
	// message, so a long one is not read whole.
	firstMessageWindow = 256 * 1024
	// menuTimeout bounds the wait for a menu of the agent to show.
	menuTimeout = 3 * time.Second
	menuPoll    = 50 * time.Millisecond
	// The prompt is cleared once the agent printed nothing for quietPeriod,
	// its restore done and the message back in its prompt, or after restoreTimeout.
	quietPeriod    = 700 * time.Millisecond
	restoreTimeout = 10 * time.Second
	upKey          = "\x1b[A"
	interruptKey   = "\x03"
)

// Marks of the menus of /rewind in the output of Claude Code, written
// without their spaces since it may draw them as cursor moves.
const (
	messageMenuMark = "tonavigate"
	restoreMenuMark = "Nevermind"
	codeOptionMark  = "Restorecodeandconversation"
)

// screenNoise is what the marks are compared without: escape sequences and spaces.
var screenNoise = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)|\x1b.|\s`)

// PastConversation is a conversation of the agent that /resume can go back to.
type PastConversation struct {
	SessionIdentifier string    `json:"sessionIdentifier"`
	FirstMessage      string    `json:"firstMessage"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

// PastConversations returns the other conversations Claude Code kept for the
// folder of the agent of a terminal, the latest first, as its /resume lists them.
func (service *Service) PastConversations(taskID string, terminalID string) ([]PastConversation, error) {
	current, err := service.currentTranscript(taskID, terminalID)
	if err != nil || current == "" {
		return []PastConversation{}, err
	}
	paths, err := filepath.Glob(filepath.Join(filepath.Dir(current), "*.jsonl"))
	if err != nil {
		return nil, err
	}
	conversations := []PastConversation{}
	for _, path := range paths {
		information, err := os.Stat(path)
		if path == current || err != nil {
			continue
		}
		identifier := strings.TrimSuffix(filepath.Base(path), ".jsonl")
		conversations = append(conversations, PastConversation{identifier, firstMessage(path), information.ModTime()})
	}
	slices.SortFunc(conversations, func(first PastConversation, second PastConversation) int {
		return second.UpdatedAt.Compare(first.UpdatedAt)
	})
	return conversations[:min(len(conversations), maximumPastConversations)], nil
}

func (service *Service) currentTranscript(taskID string, terminalID string) (string, error) {
	session, found, err := service.sessions.LatestSession(taskID, terminalID)
	if err != nil {
		return "", err
	}
	if !found || session.ProviderIdentifier != pickerProvider {
		return "", failures.New(failures.KindInvalidInput, "only Claude Code lists its conversations in the chat")
	}
	return service.transcripts.Transcript(session.ProviderIdentifier, session.ProviderSessionIdentifier), nil
}

// firstMessage is the first line the user wrote in a transcript, empty when
// the beginning of the transcript holds none.
func firstMessage(path string) string {
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer func() { _ = file.Close() }()
	messages, _ := readClaudeCode(io.LimitReader(file, firstMessageWindow))
	for _, message := range messages {
		if message.Role == RoleUser && len(message.Parts) > 0 && message.Parts[0].Kind == PartText {
			return firstLine(message.Parts[0].Text)
		}
	}
	return ""
}

// Rewind takes the conversation of the agent of a terminal back to before
// one of the user's messages, counted from the latest, which is 1, through
// the menus of /rewind. The code goes back too when asked and when Claude
// Code can restore it. The message Claude Code puts back in its prompt is
// cleared, for the chat to put it back in its own field.
func (service *Service) Rewind(taskID string, terminalID string, messagesBack int, restoreCode bool) error {
	if _, err := service.currentTranscript(taskID, terminalID); err != nil {
		return err
	}
	if messagesBack < 1 {
		return failures.New(failures.KindInvalidInput, "choose a message to go back to")
	}
	since, err := service.outputEnd(terminalID)
	if err != nil {
		return err
	}
	if err := service.Send(taskID, terminalID, "/rewind"); err != nil {
		return err
	}
	if _, err := service.awaitMark(terminalID, since, messageMenuMark); err != nil {
		return err
	}
	return service.restore(terminalID, messagesBack, restoreCode)
}

// restore picks the message in the menu of /rewind, then how to restore it.
func (service *Service) restore(terminalID string, messagesBack int, restoreCode bool) error {
	since, err := service.outputEnd(terminalID)
	if err != nil {
		return err
	}
	// The menu lists the messages oldest first and starts on the current
	// point, below the latest message.
	if err := service.terminals.Write(terminalID, strings.Repeat(upKey, messagesBack)+enterKey); err != nil {
		return err
	}
	menu, err := service.awaitMark(terminalID, since, restoreMenuMark)
	if err != nil {
		// Back out of the list of messages, which stays open.
		_ = service.terminals.Write(terminalID, escapeKey)
		return err
	}
	// The options start with "Restore code and conversation" when the code
	// can go back, and with "Restore conversation" when it cannot.
	option := "1"
	if strings.Contains(menu, codeOptionMark) && !restoreCode {
		option = "2"
	}
	if err := service.terminals.Write(terminalID, option); err != nil {
		return err
	}
	service.awaitQuiet(terminalID)
	return service.terminals.Write(terminalID, interruptKey)
}

// awaitQuiet waits until the terminal stops printing, as the agent's spinner
// does once it is done.
func (service *Service) awaitQuiet(terminalID string) {
	last, quietSince := int64(-1), time.Now()
	for deadline := time.Now().Add(restoreTimeout); time.Now().Before(deadline); time.Sleep(menuPoll) {
		end, err := service.outputEnd(terminalID)
		if err != nil {
			return
		}
		if end != last {
			last, quietSince = end, time.Now()
		} else if time.Since(quietSince) >= quietPeriod {
			return
		}
	}
}

func (service *Service) outputEnd(terminalID string) (int64, error) {
	_, end, err := service.terminals.Output(terminalID)
	return end, err
}

// awaitMark waits until the terminal printed a mark after an offset, and
// returns what it printed since, without its escape sequences and spaces.
func (service *Service) awaitMark(terminalID string, since int64, mark string) (string, error) {
	for deadline := time.Now().Add(menuTimeout); time.Now().Before(deadline); time.Sleep(menuPoll) {
		data, end, err := service.terminals.Output(terminalID)
		if err != nil {
			return "", err
		}
		printed := screenNoise.ReplaceAllString(string(data[max(0, len(data)-int(end-since)):]), "")
		if strings.Contains(printed, mark) {
			return printed, nil
		}
	}
	return "", failures.New(failures.KindConflict, "the agent did not open its rewind menu: it may be busy")
}
