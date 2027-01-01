package conversations

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const questionPayload = `{"session_id":"s1","tool_name":"AskUserQuestion","tool_input":{"questions":[
 {"question":"Which database?","header":"Database","options":[{"label":"Postgres","description":"Relational"},{"label":"SQLite","description":"A file"}],"multiSelect":false},
 {"question":"Which checks?","header":"Checks","options":[{"label":"Lint","description":""},{"label":"Tests","description":""}],"multiSelect":true}]}}`

type askResult struct {
	output json.RawMessage
	ok     bool
}

// ask runs Ask as a hook would, and waits until the request is pending.
func ask(t *testing.T, requests *Requests, event string, payload string) (<-chan askResult, Request) {
	t.Helper()
	results := make(chan askResult, 1)
	go func() {
		output, ok := requests.Ask(context.Background(), "task", "agent", event, json.RawMessage(payload))
		results <- askResult{output, ok}
	}()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if pending := requests.Pending("agent"); len(pending) == 1 {
			return results, pending[0]
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("the request never became pending")
	return nil, Request{}
}

func receive(t *testing.T, results <-chan askResult) askResult {
	t.Helper()
	select {
	case result := <-results:
		return result
	case <-time.After(2 * time.Second):
		t.Fatal("Ask did not return")
		return askResult{}
	}
}

func decode(t *testing.T, output json.RawMessage) map[string]any {
	t.Helper()
	var document struct {
		HookSpecificOutput map[string]any `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(output, &document); err != nil {
		t.Fatalf("output %s: %v", output, err)
	}
	return document.HookSpecificOutput
}

func TestRequestsLeaveTheTerminalAskWithoutAChat(t *testing.T) {
	requests := NewRequests(nil)
	if _, ok := requests.Ask(context.Background(), "task", "agent", questionEvent, json.RawMessage(questionPayload)); ok {
		t.Fatal("a question was held although no chat shows the agent")
	}
}

func TestQuestionsAreAnsweredFromTheChat(t *testing.T) {
	bus := eventbus.New()
	var changes atomic.Int32
	bus.Subscribe(RequestsChangedEvent, func(eventbus.Event) { changes.Add(1) })
	requests := NewRequests(bus)
	requests.Attach("agent")

	results, request := ask(t, requests, questionEvent, questionPayload)
	if request.Kind != RequestQuestion || len(request.Questions) != 2 || request.Questions[1].Options[1].Label != "Tests" {
		t.Fatalf("request = %+v", request)
	}
	if err := requests.Answer(request.ID, Answer{Answers: map[string]string{"Which database?": "SQLite"}}); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("a partial answer: %v", err)
	}
	answers := map[string]string{"Which database?": "SQLite", "Which checks?": "Lint, Tests"}
	if err := requests.Answer(request.ID, Answer{Answers: answers}); err != nil {
		t.Fatal(err)
	}
	result := receive(t, results)
	output := decode(t, result.output)
	input, _ := output["updatedInput"].(map[string]any)
	given, _ := input["answers"].(map[string]any)
	if !result.ok || output["hookEventName"] != "PreToolUse" || output["permissionDecision"] != "allow" ||
		given["Which checks?"] != "Lint, Tests" || input["questions"] == nil {
		t.Fatalf("output = %s", result.output)
	}
	if len(requests.Pending("agent")) != 0 || changes.Load() != 2 {
		t.Fatalf("pending = %v, changes = %d", requests.Pending("agent"), changes.Load())
	}
	if err := requests.Answer(request.ID, Answer{Answers: answers}); !failures.Is(err, failures.KindNotFound) {
		t.Fatalf("a second answer: %v", err)
	}
}

func TestPermissionsAreAllowedOrDenied(t *testing.T) {
	requests := NewRequests(nil)
	requests.Attach("agent")
	payload := `{"tool_name":"Bash","tool_input":{"command":"npm test","description":"Run the tests"},
		"permission_suggestions":[{"type":"addRules","rules":[{"toolName":"Bash","ruleContent":"npm test"}],"behavior":"allow","destination":"localSettings"}]}`

	results, request := ask(t, requests, permissionEvent, payload)
	if request.Kind != RequestPermission || request.Tool == nil || request.Tool.Summary != "npm test" || !request.CanAlwaysAllow {
		t.Fatalf("request = %+v %+v", request, request.Tool)
	}
	if err := requests.Answer(request.ID, Answer{Allow: true, Always: true}); err != nil {
		t.Fatal(err)
	}
	decision, _ := decode(t, receive(t, results).output)["decision"].(map[string]any)
	if decision["behavior"] != "allow" || decision["updatedPermissions"] == nil {
		t.Fatalf("decision = %v", decision)
	}

	results, request = ask(t, requests, permissionEvent, payload)
	if err := requests.Answer(request.ID, Answer{}); err != nil {
		t.Fatal(err)
	}
	decision, _ = decode(t, receive(t, results).output)["decision"].(map[string]any)
	if decision["behavior"] != "deny" || decision["message"] != "The user declined from the chat." {
		t.Fatalf("decision = %v", decision)
	}
}

func TestPlansAreApprovedOrKept(t *testing.T) {
	requests := NewRequests(nil)
	requests.Attach("agent")
	results, request := ask(t, requests, permissionEvent, `{"tool_name":"ExitPlanMode","tool_input":{"plan":"1. Do it"}}`)
	if request.Kind != RequestPlan || request.Plan != "1. Do it" {
		t.Fatalf("request = %+v", request)
	}
	if err := requests.Answer(request.ID, Answer{Message: "Split it in two"}); err != nil {
		t.Fatal(err)
	}
	decision, _ := decode(t, receive(t, results).output)["decision"].(map[string]any)
	if decision["behavior"] != "deny" || decision["message"] != "Split it in two" {
		t.Fatalf("decision = %v", decision)
	}
}

func TestRequestsGoBackToTheTerminal(t *testing.T) {
	requests := NewRequests(nil)
	requests.Attach("agent")

	results, request := ask(t, requests, questionEvent, questionPayload)
	requests.Release(request.ID)
	if result := receive(t, results); result.ok {
		t.Fatal("a released question was answered")
	}

	results, _ = ask(t, requests, questionEvent, questionPayload)
	requests.Detach("agent")
	if result := receive(t, results); result.ok || len(requests.Pending("agent")) != 0 {
		t.Fatal("the question stayed in a chat that closed")
	}
	if _, ok := requests.Ask(context.Background(), "task", "agent", questionEvent, json.RawMessage(questionPayload)); ok {
		t.Fatal("a detached chat held a question")
	}
}

func TestAChatThatStaysSilentKeepsItsQuestions(t *testing.T) {
	requests := NewRequests(nil)
	now := time.Now()
	requests.now = func() time.Time { return now }
	requests.Attach("agent")
	// The timers of a hidden window stop: its chat says nothing for hours.
	now = now.Add(3 * time.Hour)
	results, request := ask(t, requests, questionEvent, questionPayload)
	if err := requests.Answer(request.ID, Answer{Answers: map[string]string{"Which database?": "SQLite", "Which checks?": "Lint"}}); err != nil {
		t.Fatal(err)
	}
	if result := receive(t, results); !result.ok {
		t.Fatal("the question went to the terminal")
	}
}

func TestAPageThatLoadsAgainForgetsItsChats(t *testing.T) {
	requests := NewRequests(nil)
	requests.Attach("agent")
	results, _ := ask(t, requests, questionEvent, questionPayload)
	requests.DetachAll()
	if result := receive(t, results); result.ok {
		t.Fatal("a question stayed in a page that is gone")
	}
	if _, ok := requests.Ask(context.Background(), "task", "agent", questionEvent, json.RawMessage(questionPayload)); ok {
		t.Fatal("a page that is gone held a question")
	}
}

func TestRequestsTheChatCannotShowAreLeftToTheTerminal(t *testing.T) {
	requests := NewRequests(nil)
	requests.Attach("agent")
	for _, payload := range []struct{ event, body string }{
		{questionEvent, `{"tool_name":"Bash","tool_input":{}}`},
		{questionEvent, `{"tool_name":"AskUserQuestion","tool_input":{"questions":[]}}`},
		{permissionEvent, `{"tool_name":"AskUserQuestion","tool_input":{}}`},
		{permissionEvent, `not json`},
	} {
		if _, ok := requests.Ask(context.Background(), "task", "agent", payload.event, json.RawMessage(payload.body)); ok {
			t.Fatalf("%s %s was held", payload.event, payload.body)
		}
	}
}

func TestAnApprovedPlanGoesOnInTheChosenMode(t *testing.T) {
	requests := NewRequests(nil)
	requests.Attach("agent")
	results, request := ask(t, requests, permissionEvent, `{"tool_name":"ExitPlanMode","tool_input":{"plan":"1. Do it"}}`)
	if err := requests.Answer(request.ID, Answer{Allow: true, Mode: "plan"}); err == nil {
		t.Fatal("a plan approved in plan mode was accepted")
	}
	if err := requests.Answer(request.ID, Answer{Allow: true, Mode: "auto"}); err != nil {
		t.Fatal(err)
	}
	decision, _ := decode(t, receive(t, results).output)["decision"].(map[string]any)
	updates, _ := decision["updatedPermissions"].([]any)
	if decision["behavior"] != "allow" || len(updates) != 1 {
		t.Fatalf("decision = %v", decision)
	}
	input, _ := decision["updatedInput"].(map[string]any)
	if input["plan"] != "1. Do it" {
		t.Fatalf("updatedInput = %v", decision["updatedInput"])
	}
	update, _ := updates[0].(map[string]any)
	if update["type"] != "setMode" || update["mode"] != "auto" || update["destination"] != "session" {
		t.Fatalf("update = %v", update)
	}
}

func TestTheFactoryHoldsTheRequestsOfItsTasks(t *testing.T) {
	requests := NewRequests(nil)
	requests.Watch([]string{"task"})
	results, _ := ask(t, requests, questionEvent, questionPayload)

	// A chat shows the agent too: closing either leaves the request to the other.
	requests.Attach("agent")
	requests.Watch(nil)
	if len(requests.Pending("agent")) != 1 {
		t.Fatal("the request left the chat with the factory")
	}
	requests.Watch([]string{"task"})
	requests.Detach("agent")
	if len(requests.Pending("agent")) != 1 {
		t.Fatal("the request left the factory with the chat")
	}
	requests.Watch([]string{"other"})
	if result := receive(t, results); result.ok || len(requests.Pending("agent")) != 0 {
		t.Fatal("the request stayed in a factory that no longer shows its task")
	}
}
