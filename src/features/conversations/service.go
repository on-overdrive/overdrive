package conversations

import (
	"fmt"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"io"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// maximumMessages is how many of the latest messages a conversation sends.
const maximumMessages = 300

// submitDelay separates a message from the Enter that sends it, so the
// agent does not read the Enter as part of a paste.
const submitDelay = 120 * time.Millisecond

// Terminal sequences typed into an agent.
const (
	pasteStart = "\x1b[200~"
	pasteEnd   = "\x1b[201~"
	enterKey   = "\r"
	// escapeKey interrupts the turn of Claude Code and of Codex.
	escapeKey = "\x1b"
	// sendNowKeys are Control+X Control+S, with which Claude Code takes what
	// waits in its queue at once, since its version 2.1.275.
	sendNowKeys = "\x18\x13"
	// backspaceKey erases a character of the prompt of the agent; on an
	// empty prompt it does nothing.
	backspaceKey = "\x7f"
)

// sendNowProvider is the agent that can take its queue before its turn ends.
const sendNowProvider = "claude-code"

// readers parse the transcripts of the agents the chat supports.
var readers = map[string]func(io.Reader) ([]Message, error){
	"claude-code": readClaudeCode,
	"codex":       readCodex,
}

type cachedConversation struct {
	revision string
	messages []Message
}

// Service serves the chat of an agent and types the user's messages into
// its terminal.
type Service struct {
	sessions    SessionSource
	transcripts TranscriptLocator
	terminals   TerminalWriter
	worktrees   WorktreeSource
	requests    *Requests
	// homeDirectory holds the user's own commands and skills.
	homeDirectory string

	publisher *eventbus.Bus

	mutex sync.Mutex
	// agents is nil until UseRunningAgents.
	agents RunningAgentSource
	// runningCommands is nil until UseRunningCommands.
	runningCommands RunningCommandSource
	cache           map[string]cachedConversation
	files           map[string]cachedFiles
	// skills holds those listed in the transcripts, by path.
	skills map[string]cachedSkills
	// subagentModels holds what each subagent runs with, by transcript.
	subagentModels map[string]subagentModel
	// subagentTokens is nil until UseSubagentTokens.
	subagentTokens SubagentTokenSource
	// shells follows the background commands of each running agent, by
	// terminal; shellSnapshots holds those published, of the agents with any.
	shells         map[string]*shellTracking
	shellSnapshots map[string]domain.BackgroundShellsChangedEvent
	// remoteControls holds the running agents whose remote control is on, by
	// terminal.
	remoteControls map[string]domain.RemoteControlChangedEvent
}

// NewService returns the conversations service.
func NewService(sessions SessionSource, transcripts TranscriptLocator, terminals TerminalWriter, worktrees WorktreeSource, publisher *eventbus.Bus) *Service {
	home, _ := os.UserHomeDir()
	return &Service{
		sessions:       sessions,
		transcripts:    transcripts,
		terminals:      terminals,
		worktrees:      worktrees,
		requests:       NewRequests(publisher),
		homeDirectory:  home,
		cache:          map[string]cachedConversation{},
		files:          map[string]cachedFiles{},
		skills:         map[string]cachedSkills{},
		subagentModels: map[string]subagentModel{},
		publisher:      publisher,
		shells:         map[string]*shellTracking{},
		shellSnapshots: map[string]domain.BackgroundShellsChangedEvent{},
		remoteControls: map[string]domain.RemoteControlChangedEvent{},
	}
}

// Supported reports whether the chat reads the transcripts of an agent.
func (service *Service) Supported(providerIdentifier string) bool {
	_, found := readers[providerIdentifier]
	return found
}

// Conversation returns the chat of the agent of a terminal. When the
// transcript is at knownRevision, it says so without the messages.
func (service *Service) Conversation(taskID string, terminalID string, knownRevision string) (Conversation, error) {
	if !domain.IsAgentTerminal(taskID, terminalID) {
		return Conversation{}, failures.New(failures.KindInvalidInput, "this terminal runs no agent")
	}
	session, found, err := service.sessions.LatestSession(taskID, terminalID)
	if err != nil {
		return Conversation{}, err
	}
	if !found {
		return Conversation{Supported: true, Changed: knownRevision != "", Messages: []Message{}}, nil
	}
	read, supported := readers[session.ProviderIdentifier]
	if !supported {
		return Conversation{Supported: false, Messages: []Message{}}, nil
	}
	path := service.transcripts.Transcript(session.ProviderIdentifier, session.ProviderSessionIdentifier)
	if path == "" {
		// The agent saves its transcript once it receives a first message.
		revision := "empty:" + session.ID
		return Conversation{
			Supported:      true,
			Revision:       revision,
			Changed:        revision != knownRevision,
			Messages:       []Message{},
			AsksForTrust:   service.asksForTrust(terminalID, session, path),
			AsksInTerminal: service.asksInTerminal(terminalID),
		}, nil
	}
	information, err := os.Stat(path)
	if err != nil {
		return Conversation{}, fmt.Errorf("reading the transcript: %w", err)
	}
	revision := fmt.Sprintf("%s:%d:%d", session.ID, information.Size(), information.ModTime().UnixNano())
	asksForTrust := service.asksForTrust(terminalID, session, path)
	asksInTerminal := service.asksInTerminal(terminalID)
	if revision == knownRevision {
		return Conversation{Supported: true, Revision: revision, Changed: false, AsksForTrust: asksForTrust, AsksInTerminal: asksInTerminal}, nil
	}
	messages, err := service.messagesOf(path, revision, read)
	if err != nil {
		return Conversation{}, err
	}
	conversation := Conversation{Supported: true, Revision: revision, Changed: true, Messages: messages, AsksForTrust: asksForTrust, AsksInTerminal: asksInTerminal}
	if len(messages) > maximumMessages {
		conversation.Messages = messages[len(messages)-maximumMessages:]
		conversation.Truncated = true
	}
	return conversation, nil
}

func (service *Service) messagesOf(path string, revision string, read func(io.Reader) ([]Message, error)) ([]Message, error) {
	service.mutex.Lock()
	cached, found := service.cache[path]
	service.mutex.Unlock()
	if found && cached.revision == revision {
		return cached.messages, nil
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("reading the transcript: %w", err)
	}
	defer func() { _ = file.Close() }()
	messages, err := read(file)
	if err != nil {
		return nil, fmt.Errorf("reading the transcript: %w", err)
	}
	if messages == nil {
		messages = []Message{}
	}
	service.mutex.Lock()
	service.cache[path] = cachedConversation{revision: revision, messages: messages}
	service.mutex.Unlock()
	return messages, nil
}

// Send types a message into the agent of a terminal and submits it. A
// message of several lines is pasted, so its line breaks stay in it.
func (service *Service) Send(taskID string, terminalID string, text string) error {
	if !domain.IsAgentTerminal(taskID, terminalID) {
		return failures.New(failures.KindInvalidInput, "this terminal runs no agent")
	}
	text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	if text == "" {
		return failures.New(failures.KindInvalidInput, "write a message first")
	}
	session, found, err := service.sessions.LatestSession(taskID, terminalID)
	if err != nil {
		return err
	}
	if found && service.asksForTrust(terminalID, session, service.transcripts.Transcript(session.ProviderIdentifier, session.ProviderSessionIdentifier)) {
		return failures.New(failures.KindConflict, "the agent asks whether to trust this folder: answer it in its terminal first")
	}
	// A message is pasted, so its line breaks stay in it and the agent
	// attaches the images whose paths it holds. A slash command is typed, as
	// the agent runs only a command it reads as typed.
	typed := pasteStart + text + pasteEnd
	if strings.HasPrefix(text, "/") && !strings.Contains(text, "\n") {
		typed = text
	}
	if err := service.terminals.Write(terminalID, typed); err != nil {
		return err
	}
	time.Sleep(submitDelay)
	return service.terminals.Write(terminalID, enterKey)
}

// SendNow makes the agent of a terminal read the messages that wait in its
// queue without waiting for the end of its work, with the given one behind
// them unless it is empty. The agent moves its running commands to the
// background, or stops its answer when it has nothing to move.
func (service *Service) SendNow(taskID string, terminalID string, text string) error {
	if !domain.IsAgentTerminal(taskID, terminalID) {
		return failures.New(failures.KindInvalidInput, "this terminal runs no agent")
	}
	session, found, err := service.sessions.LatestSession(taskID, terminalID)
	if err != nil {
		return err
	}
	if !found || session.ProviderIdentifier != sendNowProvider {
		return failures.New(failures.KindInvalidInput, "this agent cannot take a message before its turn ends")
	}
	if strings.TrimSpace(text) != "" {
		if err := service.Send(taskID, terminalID, text); err != nil {
			return err
		}
		time.Sleep(submitDelay)
	}
	return service.terminals.Write(terminalID, sendNowKeys)
}

// TakeBackQueued takes back the messages that wait in the queue of the agent
// of a terminal, to edit them before they are sent: the up arrow moves them
// to the prompt of Claude Code, which is then erased, as the chat holds them
// now. text is what waits, so that the erasing stops with it.
func (service *Service) TakeBackQueued(taskID string, terminalID string, text string) error {
	if !domain.IsAgentTerminal(taskID, terminalID) {
		return failures.New(failures.KindInvalidInput, "this terminal runs no agent")
	}
	session, found, err := service.sessions.LatestSession(taskID, terminalID)
	if err != nil {
		return err
	}
	if !found || session.ProviderIdentifier != sendNowProvider {
		return failures.New(failures.KindInvalidInput, "this agent cannot give back its queue")
	}
	if strings.TrimSpace(text) == "" {
		return nil
	}
	if err := service.terminals.Write(terminalID, upKey); err != nil {
		return err
	}
	time.Sleep(submitDelay)
	// The agent joins the messages with line breaks: a few more keys erase
	// them too, and more do nothing on an empty prompt.
	count := utf8.RuneCountInString(text) + 2*strings.Count(text, "\n") + 8
	return service.terminals.Write(terminalID, strings.Repeat(backspaceKey, count))
}

// imageReaders find an image in the transcripts that keep them.
var imageReaders = map[string]func(io.Reader, string) (string, bool, error){
	"claude-code": readClaudeImage,
}

// Image returns an image the user sent to the agent of a terminal, as a data
// URL, from the reference of its part.
func (service *Service) Image(taskID string, terminalID string, reference string) (string, error) {
	if !domain.IsAgentTerminal(taskID, terminalID) {
		return "", failures.New(failures.KindInvalidInput, "this terminal runs no agent")
	}
	session, found, err := service.sessions.LatestSession(taskID, terminalID)
	if err != nil {
		return "", err
	}
	read, supported := imageReaders[session.ProviderIdentifier]
	path := service.transcripts.Transcript(session.ProviderIdentifier, session.ProviderSessionIdentifier)
	if !found || !supported || path == "" {
		return "", failures.New(failures.KindNotFound, "the image is no longer in the conversation")
	}
	file, err := os.Open(path)
	if err != nil {
		return "", failures.Wrap(failures.KindNotFound, "could not open the conversation", err)
	}
	defer func() { _ = file.Close() }()
	image, found, err := read(file, reference)
	if err != nil {
		return "", fmt.Errorf("could not read the conversation: %w", err)
	}
	if !found {
		return "", failures.New(failures.KindNotFound, "the image is no longer in the conversation")
	}
	return image, nil
}

// Requests returns what holds the agents' questions and permission requests
// for the chat, for the hooks to wait on.
func (service *Service) Requests() *Requests {
	return service.requests
}

// AttachChat tells that a chat shows the agent of a terminal: its questions
// and permission requests wait for an answer there, until DetachChat.
func (service *Service) AttachChat(taskID string, terminalID string) error {
	if !domain.IsAgentTerminal(taskID, terminalID) {
		return failures.New(failures.KindInvalidInput, "this terminal runs no agent")
	}
	service.requests.Attach(terminalID)
	return nil
}

// DetachChat tells that the chat no longer shows the agent: its requests go
// back to its terminal.
func (service *Service) DetachChat(taskID string, terminalID string) error {
	if !domain.IsAgentTerminal(taskID, terminalID) {
		return failures.New(failures.KindInvalidInput, "this terminal runs no agent")
	}
	service.requests.Detach(terminalID)
	return nil
}

// PendingRequests returns the questions and permission requests the agent
// of a terminal waits on.
func (service *Service) PendingRequests(taskID string, terminalID string) ([]Request, error) {
	if !domain.IsAgentTerminal(taskID, terminalID) {
		return nil, failures.New(failures.KindInvalidInput, "this terminal runs no agent")
	}
	return service.requests.Pending(terminalID), nil
}

// AnswerRequest answers a question or a permission request.
func (service *Service) AnswerRequest(requestID string, answer Answer) error {
	return service.requests.Answer(requestID, answer)
}

// ReleaseRequest lets the agent ask in its terminal instead.
func (service *Service) ReleaseRequest(requestID string) {
	service.requests.Release(requestID)
}

// Interrupt stops the current turn of the agent of a terminal.
func (service *Service) Interrupt(taskID string, terminalID string) error {
	if !domain.IsAgentTerminal(taskID, terminalID) {
		return failures.New(failures.KindInvalidInput, "this terminal runs no agent")
	}
	return service.terminals.Write(terminalID, escapeKey)
}
