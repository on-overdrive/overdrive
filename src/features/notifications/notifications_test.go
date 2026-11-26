package notifications

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

type recordingSink struct {
	mutex    sync.Mutex
	statuses []domain.TaskStatus
	sessions []string
	hooks    bool
}

func (sink *recordingSink) SetAgentStatus(_ string, _ string, status domain.TaskStatus) {
	sink.mutex.Lock()
	defer sink.mutex.Unlock()
	sink.statuses = append(sink.statuses, status)
}
func (sink *recordingSink) RecordProviderSession(_ string, _ string, identifier string) {
	sink.mutex.Lock()
	defer sink.mutex.Unlock()
	sink.sessions = append(sink.sessions, identifier)
}
func (sink *recordingSink) AgentUsesHooks(string, string) bool { return sink.hooks }
func (sink *recordingSink) IsDetectedAgent(string) bool        { return false }
func (sink *recordingSink) last() domain.TaskStatus {
	sink.mutex.Lock()
	defer sink.mutex.Unlock()
	if len(sink.statuses) == 0 {
		return ""
	}
	return sink.statuses[len(sink.statuses)-1]
}

func TestHookListenerRejectsAWrongTokenAndDispatchesReports(t *testing.T) {
	sink := &recordingSink{}
	listener, err := NewHookListener(sink)
	if err != nil {
		t.Fatal(err)
	}

	send := func(token string, body string) int {
		request := httptest.NewRequest(http.MethodPost, hookPath, strings.NewReader(body))
		request.Header.Set(HookTokenHeader, token)
		recorder := httptest.NewRecorder()
		listener.handle(recorder, request)
		return recorder.Code
	}

	if code := send("wrong", `{"taskId":"task","event":"needsInput"}`); code != http.StatusForbidden {
		t.Fatalf("wrong token answered %d", code)
	}
	if code := send(listener.token, `{"taskId":"task","event":"needsInput","payload":{"session_id":"abc"}}`); code != http.StatusNoContent {
		t.Fatalf("valid report answered %d", code)
	}
	if sink.last() != domain.TaskStatusWaitingForInput || len(sink.sessions) != 1 || sink.sessions[0] != "abc" {
		t.Fatalf("sink = %+v", sink)
	}
}

func TestReadPayloadPrefersAJSONArgument(t *testing.T) {
	payload := ReadHookPayload([]string{"turnCompleted", `{"type":"agent-turn-complete"}`}, bytes.NewBufferString(`{"ignored":true}`))
	if string(payload) != `{"type":"agent-turn-complete"}` {
		t.Fatalf("payload = %s", payload)
	}
	if payload := ReadHookPayload(nil, bytes.NewBufferString("not json")); payload != nil {
		t.Fatalf("payload = %s, want nil", payload)
	}
}

func TestAsksForAttention(t *testing.T) {
	cases := map[string]bool{
		"plain output":                      false,
		"\x1b]0;window title\x07":           false,
		"\x1b]0;title\x1b\\":                false,
		"done\x07":                          true,
		"\x1b]9;Agent needs you\x07":        true,
		"\x1b]777;notify;Agent;Waiting\x07": true,
	}
	for chunk, expected := range cases {
		if asksForAttention([]byte(chunk)) != expected {
			t.Errorf("asksForAttention(%q) = %v, want %v", chunk, !expected, expected)
		}
	}
}

func TestActivityDetectorReportsWorkThenSilence(t *testing.T) {
	sink := &recordingSink{}
	detector := NewActivityDetector(sink)
	clock := time.Unix(0, 0)
	detector.now = func() time.Time { return clock }
	agentTerminal := domain.AgentTerminalID("task")

	detector.ObserveOutput(agentTerminal, "task", []byte("k"))
	if sink.last() != "" {
		t.Fatalf("a keystroke echo changed the status to %s", sink.last())
	}

	detector.ObserveOutput(agentTerminal, "task", bytes.Repeat([]byte("x"), burstThreshold))
	if sink.last() != domain.TaskStatusRunning {
		t.Fatalf("status = %s, want running", sink.last())
	}

	clock = clock.Add(quietDelay)
	detector.checkQuietAgents()
	if sink.last() != domain.TaskStatusCompleted {
		t.Fatalf("status = %s, want completed", sink.last())
	}
}

func TestActivityDetectorIgnoresAgentsWithHooks(t *testing.T) {
	sink := &recordingSink{hooks: true}
	detector := NewActivityDetector(sink)

	detector.ObserveOutput(domain.AgentTerminalID("task"), "task", bytes.Repeat([]byte("x"), burstThreshold*2))
	if sink.last() != "" {
		t.Fatalf("status = %s, want no change", sink.last())
	}
}

func TestSendHookReportReachesTheListener(t *testing.T) {
	sink := &recordingSink{}
	listener, err := NewHookListener(sink)
	if err != nil {
		t.Fatal(err)
	}
	if err := listener.Start(); err != nil {
		t.Fatal(err)
	}
	defer listener.Stop()

	for name, value := range listener.Environment("task", "task:agent") {
		t.Setenv(name, value)
	}
	if err := SendHookReport("turnCompleted", ReadHookPayload(nil, strings.NewReader(`{"session_id":"from-stdin"}`))); err != nil {
		t.Fatalf("SendHookReport() error = %v", err)
	}
	if sink.last() != domain.TaskStatusCompleted || len(sink.sessions) != 1 || sink.sessions[0] != "from-stdin" {
		t.Fatalf("sink = %+v", sink)
	}
}
