package conversations

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Hook events that wait for the user, as the agents report them.
const (
	questionEvent   = "question"
	permissionEvent = "permission"
)

// Kinds of requests.
const (
	RequestQuestion   = "question"
	RequestPermission = "permission"
	// RequestPlan asks to approve the plan of an agent in plan mode.
	RequestPlan = "plan"
)

// RequestsChangedEvent is published when a request is asked or settled.
const RequestsChangedEvent = "conversation:requests-changed"

// Request is a question or a permission request of an agent, waiting for
// the user's answer in the chat.
type Request struct {
	ID         string `json:"id"`
	TaskID     string `json:"taskId"`
	TerminalID string `json:"terminalId"`
	Kind       string `json:"kind"`
	// Questions are those of a question.
	Questions []Question `json:"questions"`
	// Tool describes what a permission request would let the agent do.
	Tool *ToolCall `json:"tool"`
	// Plan is the plan a plan request asks to approve, in Markdown.
	Plan string `json:"plan"`
	// CanAlwaysAllow tells whether the agent offers to stop asking.
	CanAlwaysAllow bool      `json:"canAlwaysAllow"`
	AskedAt        time.Time `json:"askedAt"`
}

// Question is a question of the agent, with the answers it suggests.
type Question struct {
	Question    string           `json:"question"`
	Header      string           `json:"header"`
	Options     []QuestionOption `json:"options"`
	MultiSelect bool             `json:"multiSelect"`
}

// QuestionOption is an answer the agent suggests.
type QuestionOption struct {
	Label       string `json:"label"`
	Description string `json:"description"`
}

// Answer is the user's answer to a request.
type Answer struct {
	// Answers are the answers to a question, by question; the labels of a
	// question with several choices are joined with ", ".
	Answers map[string]string `json:"answers"`
	// Allow grants a permission or approves a plan; Always stops asking.
	Allow  bool `json:"allow"`
	Always bool `json:"always"`
	// Message tells the agent why a request was declined.
	Message string `json:"message"`
	// Mode is the permission mode an approved plan goes on in, such as auto
	// or default; empty keeps the mode the agent was in before planning.
	Mode string `json:"mode"`
}

// planModes are the permission modes an approved plan can go on in.
var planModes = map[string]bool{"default": true, "acceptEdits": true, "auto": true}

type pendingRequest struct {
	request Request
	payload hookPayload
	// answered receives the hook output, or nil to let the terminal ask.
	answered chan json.RawMessage
}

type hookPayload struct {
	ToolName              string                     `json:"tool_name"`
	ToolInput             map[string]json.RawMessage `json:"tool_input"`
	PermissionSuggestions json.RawMessage            `json:"permission_suggestions"`
}

// Requests holds the questions and permission requests of the agents a chat
// shows, until the user answers them there.
type Requests struct {
	publisher *eventbus.Bus
	now       func() time.Time

	mutex sync.Mutex
	// attached holds the terminals whose agent a chat shows. It does not
	// expire: the timers of a hidden window stop, so its chats could not say
	// they are still there.
	attached map[string]bool
	// watched holds the tasks whose agents the factory shows, all at once.
	watched map[string]bool
	pending map[string]*pendingRequest
}

// NewRequests returns the requests desk.
func NewRequests(publisher *eventbus.Bus) *Requests {
	return &Requests{publisher: publisher, now: time.Now, attached: map[string]bool{}, pending: map[string]*pendingRequest{}}
}

// Attach tells that a chat shows the agent of a terminal, until Detach.
func (requests *Requests) Attach(terminalID string) {
	requests.mutex.Lock()
	defer requests.mutex.Unlock()
	requests.attached[terminalID] = true
}

// Watch tells which tasks the factory shows, in place of those it showed: the
// requests of their agents wait for an answer there. Those of the others go
// back to their terminal, unless a chat shows them.
func (requests *Requests) Watch(taskIDs []string) {
	requests.mutex.Lock()
	requests.watched = map[string]bool{}
	for _, taskID := range taskIDs {
		requests.watched[taskID] = true
	}
	released := requests.takeUnseen()
	requests.mutex.Unlock()
	requests.giveBack(released)
}

// takeUnseen removes the requests that neither a chat nor the factory shows.
// The mutex must be held.
func (requests *Requests) takeUnseen() []*pendingRequest {
	unseen := []*pendingRequest{}
	for id, pending := range requests.pending {
		if !requests.seen(pending.request.TaskID, pending.request.TerminalID) {
			unseen = append(unseen, pending)
			delete(requests.pending, id)
		}
	}
	return unseen
}

func (requests *Requests) seen(taskID string, terminalID string) bool {
	return requests.attached[terminalID] || requests.watched[taskID]
}

func (requests *Requests) giveBack(released []*pendingRequest) {
	for _, pending := range released {
		pending.answered <- nil
		requests.changed(pending.request)
	}
}

// Detach tells that no chat shows the agent any more: its requests go back
// to its terminal.
func (requests *Requests) Detach(terminalID string) {
	requests.detach(func(attached string) bool { return attached == terminalID })
}

// DetachAll forgets every chat, as when the page that showed them loads
// again without having closed them, and the factory.
func (requests *Requests) DetachAll() {
	requests.mutex.Lock()
	requests.watched = nil
	requests.mutex.Unlock()
	requests.detach(func(string) bool { return true })
}

func (requests *Requests) detach(matches func(terminalID string) bool) {
	requests.mutex.Lock()
	for terminalID := range requests.attached {
		if matches(terminalID) {
			delete(requests.attached, terminalID)
		}
	}
	released := requests.takeUnseen()
	requests.mutex.Unlock()
	requests.giveBack(released)
}

// Pending returns the requests of the agent of a terminal, the oldest first.
func (requests *Requests) Pending(terminalID string) []Request {
	requests.mutex.Lock()
	defer requests.mutex.Unlock()
	found := []Request{}
	for _, pending := range requests.pending {
		if pending.request.TerminalID == terminalID {
			found = append(found, pending.request)
		}
	}
	sort.Slice(found, func(first, second int) bool { return found[first].AskedAt.Before(found[second].AskedAt) })
	return found
}

// Answer answers a request; the agent goes on with the answer.
func (requests *Requests) Answer(requestID string, answer Answer) error {
	requests.mutex.Lock()
	pending, found := requests.pending[requestID]
	requests.mutex.Unlock()
	if !found {
		return failures.New(failures.KindNotFound, "the agent no longer waits for this answer")
	}
	output, err := hookOutput(pending, answer)
	if err != nil {
		return err
	}
	if !requests.settle(requestID, output) {
		return failures.New(failures.KindNotFound, "the agent no longer waits for this answer")
	}
	return nil
}

// Release lets the agent ask in its terminal instead.
func (requests *Requests) Release(requestID string) {
	requests.settle(requestID, nil)
}

func (requests *Requests) settle(requestID string, output json.RawMessage) bool {
	requests.mutex.Lock()
	pending, found := requests.pending[requestID]
	delete(requests.pending, requestID)
	requests.mutex.Unlock()
	if !found {
		return false
	}
	pending.answered <- output
	requests.changed(pending.request)
	return true
}

// Ask holds a question or a permission request until the user answers it in
// the chat, and returns the output of the hook. It returns false at once
// when neither a chat nor the factory shows the agent, and once they stop
// showing it.
func (requests *Requests) Ask(ctx context.Context, taskID string, terminalID string, event string, raw json.RawMessage) (json.RawMessage, bool) {
	var payload hookPayload
	if json.Unmarshal(raw, &payload) != nil {
		return nil, false
	}
	request, ok := newRequest(event, payload)
	if !ok {
		return nil, false
	}
	request.ID = randomIdentifier()
	request.TaskID = taskID
	request.TerminalID = terminalID
	request.AskedAt = requests.now()
	pending := &pendingRequest{request: request, payload: payload, answered: make(chan json.RawMessage, 1)}

	requests.mutex.Lock()
	if !requests.seen(taskID, terminalID) {
		requests.mutex.Unlock()
		return nil, false
	}
	requests.pending[request.ID] = pending
	requests.mutex.Unlock()
	requests.changed(request)

	select {
	case output := <-pending.answered:
		return output, output != nil
	case <-ctx.Done():
		requests.Release(request.ID)
		return nil, false
	}
}

func (requests *Requests) changed(request Request) {
	if requests.publisher != nil {
		requests.publisher.Publish(RequestsChangedEvent, map[string]string{"taskId": request.TaskID, "terminalId": request.TerminalID})
	}
}

// newRequest reads what the agent asks; false when the chat cannot show it.
func newRequest(event string, payload hookPayload) (Request, bool) {
	switch {
	case event == questionEvent && payload.ToolName == "AskUserQuestion":
		var questions []Question
		if json.Unmarshal(payload.ToolInput["questions"], &questions) != nil || len(questions) == 0 {
			return Request{}, false
		}
		for _, question := range questions {
			if strings.TrimSpace(question.Question) == "" {
				return Request{}, false
			}
		}
		return Request{Kind: RequestQuestion, Questions: questions}, true
	case event == permissionEvent && payload.ToolName == "ExitPlanMode":
		var plan string
		_ = json.Unmarshal(payload.ToolInput["plan"], &plan)
		return Request{Kind: RequestPlan, Plan: plan}, true
	case event == permissionEvent && payload.ToolName != "" && payload.ToolName != "AskUserQuestion":
		input, _ := json.Marshal(payload.ToolInput)
		tool := claudeTool(claudeBlock{Name: payload.ToolName, Input: input})
		var suggestions []json.RawMessage
		_ = json.Unmarshal(payload.PermissionSuggestions, &suggestions)
		return Request{Kind: RequestPermission, Tool: tool, CanAlwaysAllow: len(suggestions) > 0}, true
	}
	return Request{}, false
}

// hookOutput is what the hook prints for Claude Code to go on with the answer.
func hookOutput(pending *pendingRequest, answer Answer) (json.RawMessage, error) {
	request := pending.request
	switch request.Kind {
	case RequestQuestion:
		answers := map[string]string{}
		for _, question := range request.Questions {
			text := strings.TrimSpace(answer.Answers[question.Question])
			if text == "" {
				return nil, failures.New(failures.KindInvalidInput, "answer every question first")
			}
			answers[question.Question] = text
		}
		input := map[string]any{}
		for key, value := range pending.payload.ToolInput {
			input[key] = value
		}
		input["answers"] = answers
		return json.Marshal(map[string]any{"hookSpecificOutput": map[string]any{
			"hookEventName":      "PreToolUse",
			"permissionDecision": "allow",
			"updatedInput":       input,
		}})
	default:
		decision := map[string]any{"behavior": "deny"}
		if answer.Allow {
			decision["behavior"] = "allow"
			if answer.Always && request.CanAlwaysAllow {
				decision["updatedPermissions"] = pending.payload.PermissionSuggestions
			}
			if request.Kind == RequestPlan {
				// Claude Code keeps its own menu for a tool that asks the user,
				// such as ExitPlanMode, unless the hook hands its input back.
				decision["updatedInput"] = pending.payload.ToolInput
			}
			if request.Kind == RequestPlan && answer.Mode != "" {
				if !planModes[answer.Mode] {
					return nil, failures.New(failures.KindInvalidInput, "unknown permission mode "+answer.Mode)
				}
				decision["updatedPermissions"] = []map[string]string{
					{"type": "setMode", "mode": answer.Mode, "destination": "session"},
				}
			}
		} else {
			message := strings.TrimSpace(answer.Message)
			if message == "" {
				message = "The user declined from the chat."
				if request.Kind == RequestPlan {
					message = "The user wants to keep planning."
				}
			}
			decision["message"] = message
		}
		return json.Marshal(map[string]any{"hookSpecificOutput": map[string]any{
			"hookEventName": "PermissionRequest",
			"decision":      decision,
		}})
	}
}

func randomIdentifier() string {
	bytes := make([]byte, 12)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
