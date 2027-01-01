package conversations

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

type guidedSession struct{ provider string }

func (source guidedSession) LatestSession(string, string) (domain.AgentSession, bool, error) {
	return domain.AgentSession{ID: "session", ProviderIdentifier: source.provider}, true, nil
}

type guidedTranscript struct{ path string }

func (locator guidedTranscript) Transcript(string, string) string { return locator.path }

const (
	claudeAsked       = `{"type":"user","uuid":"u1","message":{"role":"user","content":"Fix it"}}` + "\n"
	claudeToolStarted = claudeAsked + `{"type":"assistant","uuid":"a1","message":{"id":"m1","role":"assistant","content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"rm -rf dist"}}]}}` + "\n"
	claudeAnswered    = claudeAsked + `{"type":"assistant","uuid":"a1","message":{"id":"m1","role":"assistant","content":[{"type":"text","text":"Shall I push?"}]}}` + "\n"
	codexAsked        = `{"type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"Fix it"}]}}` + "\n"
	codexToolStarted  = codexAsked + `{"type":"response_item","payload":{"type":"function_call","name":"shell","arguments":"{}","call_id":"c1"}}` + "\n"
	codexToolDone     = codexToolStarted + `{"type":"response_item","payload":{"type":"function_call_output","call_id":"c1","output":"ok"}}` + "\n"
)

func TestGuideNeverTypesOverARequest(t *testing.T) {
	running := GuidedAgent{TaskID: "task", TerminalID: domain.AgentTerminalID("task"), Running: true, ReportsRequests: true}
	with := func(change func(*GuidedAgent)) GuidedAgent {
		agent := running
		change(&agent)
		return agent
	}
	silent := with(func(agent *GuidedAgent) { agent.ReportsRequests = false })
	cases := []struct {
		name       string
		provider   string
		transcript string
		agent      GuidedAgent
		typed      bool
	}{
		{"at its prompt", "claude-code", claudeAnswered, running, true},
		{"its turn ended with a question", "claude-code", claudeAnswered, with(func(agent *GuidedAgent) { agent.Waiting = true }), true},
		{"a command runs", "claude-code", claudeToolStarted, with(func(agent *GuidedAgent) { agent.Working = true }), true},
		{"it asks for a permission", "claude-code", claudeToolStarted, with(func(agent *GuidedAgent) { agent.Waiting = true }), false},
		{"a subagent asks for a permission", "claude-code", claudeAnswered, with(func(agent *GuidedAgent) { agent.Asking = true }), false},
		{"not started yet", "claude-code", "", running, false},
		{"not running", "claude-code", claudeAnswered, with(func(agent *GuidedAgent) { agent.Running = false }), false},
		{"Codex may ask for a permission", "codex", codexToolStarted, silent, false},
		{"Codex ran its command", "codex", codexToolDone, silent, true},
		{"OpenCode at its prompt", "opencode", "", running, true},
		{"OpenCode asks", "opencode", "", with(func(agent *GuidedAgent) { agent.Waiting = true }), false},
		{"a custom agent", "custom", "", silent, false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			path := ""
			if testCase.transcript != "" {
				path = filepath.Join(t.TempDir(), "transcript.jsonl")
				if err := os.WriteFile(path, []byte(testCase.transcript), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			terminal := &recordingTerminal{}
			service := NewService(guidedSession{testCase.provider}, guidedTranscript{path}, terminal, nil, nil)
			err := Guide(service, testCase.agent, "Keep the route", false)
			if (err == nil) != testCase.typed || (len(terminal.writes) > 0) != testCase.typed {
				t.Fatalf("error = %v, typed %q", err, terminal.writes)
			}
		})
	}
}

func TestGuideCannotLeaveThePaste(t *testing.T) {
	path := filepath.Join(t.TempDir(), "transcript.jsonl")
	if err := os.WriteFile(path, []byte(claudeAnswered), 0o600); err != nil {
		t.Fatal(err)
	}
	terminal := &recordingTerminal{}
	service := NewService(guidedSession{"claude-code"}, guidedTranscript{path}, terminal, nil, nil)
	agent := GuidedAgent{TaskID: "task", TerminalID: domain.AgentTerminalID("task"), Running: true, ReportsRequests: true}
	if err := Guide(service, agent, "one\n\x1b[201~\r\x03two", false); err != nil {
		t.Fatal(err)
	}
	if typed := terminal.writes[0]; typed != pasteStart+"one\n[201~two"+pasteEnd {
		t.Fatalf("typed %q", typed)
	}
}

func TestInterruptOnlyStopsATurn(t *testing.T) {
	terminal := &recordingTerminal{}
	service := NewService(guidedSession{"claude-code"}, guidedTranscript{}, terminal, nil, nil)
	agent := GuidedAgent{TaskID: "task", TerminalID: domain.AgentTerminalID("task"), Running: true}
	if InterruptGuided(service, agent) == nil {
		t.Fatal("an agent at its prompt was interrupted")
	}
	agent.Working, agent.Asking = true, true
	if InterruptGuided(service, agent) == nil {
		t.Fatal("the interruption would answer a request")
	}
	agent.Asking = false
	if err := InterruptGuided(service, agent); err != nil || strings.Join(terminal.writes, "") != escapeKey {
		t.Fatalf("error = %v, typed %q", err, terminal.writes)
	}
}

func TestTellForUserReachesAnAgentWithoutAnInstruction(t *testing.T) {
	terminalID := domain.AgentTerminalID("task")
	running := GuidedAgent{TaskID: "task", TerminalID: terminalID, Running: true, ReportsRequests: true}
	asking := running
	asking.Asking = true
	cases := map[string]struct {
		printed string
		agent   GuidedAgent
		typed   bool
	}{
		"at its first prompt":  {printed: "Welcome to Claude Code\r\n❯ ", agent: running, typed: true},
		"asks to trust":        {printed: trustQuestionOfARepository, agent: running},
		"asks something new":   {printed: "Use this key?\r\n❯ No\r\n  Yes\r\nEnter to confirm · esc to cancel", agent: running},
		"asks for permission":  {printed: "❯ ", agent: asking},
		"does not run anymore": {printed: "❯ ", agent: GuidedAgent{TaskID: "task", TerminalID: terminalID}},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			terminal := &rewindTerminal{printed: testCase.printed}
			service := NewService(guidedSession{"claude-code"}, guidedTranscript{}, terminal, nil, nil)
			err := TellForUser(service, testCase.agent, "Add a sentence")
			if (err == nil) != testCase.typed || (len(terminal.writes) > 0) != testCase.typed {
				t.Fatalf("error = %v, typed %q", err, terminal.writes)
			}
		})
	}
}
