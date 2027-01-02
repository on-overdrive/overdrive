package conversations

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

// claudeTurn is a turn that tells what it does, runs a command, then asks.
const claudeTurn = `{"type":"user","uuid":"u1","timestamp":"2027-01-02T10:00:00Z","message":{"role":"user","content":"Add discounts"}}
{"type":"assistant","uuid":"a1","timestamp":"2027-01-02T10:00:01Z","message":{"id":"m1","role":"assistant","content":[{"type":"text","text":"I look at the cart."}]}}
{"type":"assistant","uuid":"a2","timestamp":"2027-01-02T10:00:02Z","message":{"id":"m1","role":"assistant","content":[{"type":"tool_use","id":"t1","name":"Bash","input":{"command":"ls"}}]}}
`

const claudeQuestion = `{"type":"user","uuid":"u2","timestamp":"2027-01-02T10:00:03Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"t1","content":"cart.ts"}]}}
{"type":"assistant","uuid":"a3","timestamp":"2027-01-02T10:00:04Z","message":{"id":"m2","role":"assistant","content":[{"type":"text","text":"The total has half cents."}]}}
{"type":"assistant","uuid":"a4","timestamp":"2027-01-02T10:00:05Z","message":{"id":"m2","role":"assistant","content":[{"type":"text","text":"Should I round down?"}]}}
`

const nextRequest = `{"type":"user","uuid":"u3","timestamp":"2027-01-02T10:01:00Z","message":{"role":"user","content":"Yes"}}
`

func TestLastWordsOfEachAgent(t *testing.T) {
	question := "The total has half cents.\n\nShould I round down?"
	cases := map[string]struct {
		provider   string
		transcript string
		want       LastWords
	}{
		"before its first message":      {provider: "claude-code", want: LastWords{Supported: true, Changed: true}},
		"while a tool runs":             {provider: "claude-code", transcript: claudeTurn, want: LastWords{Supported: true, Changed: true, Text: "I look at the cart.", ToolUnderWay: true}},
		"after its last tool alone":     {provider: "claude-code", transcript: claudeTurn + claudeQuestion, want: LastWords{Supported: true, Changed: true, Text: question}},
		"once the user answered":        {provider: "claude-code", transcript: claudeTurn + claudeQuestion + nextRequest, want: LastWords{Supported: true, Changed: true, Text: question}},
		"of Codex":                      {provider: "codex", transcript: codexTranscript, want: LastWords{Supported: true, Changed: true, Text: "Done."}},
		"of OpenCode, not read":         {provider: "opencode", transcript: claudeTurn},
		"of Pi, not read":               {provider: "pi", transcript: claudeTurn},
		"of Kimi Code, not read":        {provider: "kimi", transcript: claudeTurn},
		"of a custom command, not read": {provider: "custom", transcript: claudeTurn},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			transcripts := fakeTranscripts{}
			if testCase.transcript != "" {
				path := filepath.Join(t.TempDir(), "s1.jsonl")
				if err := os.WriteFile(path, []byte(testCase.transcript), 0o644); err != nil {
					t.Fatal(err)
				}
				transcripts["s1"] = path
			}
			terminalID := domain.AgentTerminalID("task")
			service := NewService(fakeSessions{terminalID: {ID: "1", ProviderIdentifier: testCase.provider, ProviderSessionIdentifier: "s1"}},
				transcripts, &recordingTerminal{}, fakeWorktrees{}, nil)
			words, err := service.LastWords("task", "")
			if err != nil {
				t.Fatal(err)
			}
			revision := words.Revision
			words.Revision = ""
			if words != testCase.want {
				t.Fatalf("words = %+v, want %+v", words, testCase.want)
			}
			if again, err := service.LastWords("task", revision); err != nil || again.Changed || again.Text != "" {
				t.Fatalf("the same words were sent again: %+v, %v", again, err)
			}
		})
	}
}
