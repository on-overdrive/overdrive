package app

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/conversations"
	"github.com/overdrive-app/overdrive/src/features/notifications"
)

type silentSink struct{}

func (silentSink) SetAgentStatus(string, string, domain.TaskStatus) {}
func (silentSink) RecordProviderSession(string, string, string)     {}
func (silentSink) AgentUsesHooks(string, string) bool               { return true }
func (silentSink) IsDetectedAgent(string) bool                      { return true }

const askUserQuestionPayload = `{"session_id":"s1","hook_event_name":"PreToolUse","tool_name":"AskUserQuestion","tool_use_id":"toolu_1","tool_input":{"questions":[{"question":"Which database?","header":"Database","options":[{"label":"Postgres","description":"Relational"},{"label":"SQLite","description":"A file"}],"multiSelect":false}]}}`

func TestAskUserQuestionReachesTheChatAndIsAnswered(t *testing.T) {
	listener, err := notifications.NewHookListener(silentSink{})
	if err != nil {
		t.Fatal(err)
	}
	desk := conversations.NewRequests(nil)
	listener.SetRequestDesk(desk)
	listener.SetOpenRequestTracker(notifications.NewOpenRequestTracker())
	if err := listener.Start(); err != nil {
		t.Fatal(err)
	}
	defer listener.Stop()
	agentTerminal := domain.AgentTerminalID("task")
	for name, value := range listener.Environment("task", agentTerminal) {
		t.Setenv(name, value)
	}
	desk.Attach(agentTerminal)

	payload := json.RawMessage(askUserQuestionPayload)
	go func() { _ = notifications.SendHookReport("toolStarted", payload) }()
	output := make(chan []byte, 1)
	go func() { output <- notifications.AskHook("question", payload) }()

	request := waitForRequest(t, desk, agentTerminal)
	answer := conversations.Answer{Answers: map[string]string{"Which database?": "Postgres"}}
	if err := desk.Answer(request.ID, answer); err != nil {
		t.Fatal(err)
	}
	select {
	case printed := <-output:
		if !strings.Contains(string(printed), `"answers":{"Which database?":"Postgres"}`) {
			t.Fatalf("hook output = %s", printed)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("the hook never got the answer")
	}
}

func waitForRequest(t *testing.T, desk *conversations.Requests, terminalID string) conversations.Request {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if pending := desk.Pending(terminalID); len(pending) == 1 {
			return pending[0]
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("the question never reached the chat")
	return conversations.Request{}
}
