package conversations

import (
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

// trustQuestion is what Claude Code prints on Windows, where the cursor moves
// in place of the spaces and the line breaks.
const trustQuestion = "\x1b[1m\x1b[3;2HAccessing\x1b[1Cworkspace:\x1b[m\x1b[14;2H❯\x1b[1CNo,\x1b[1Cexit\x1b[m" +
	"\x1b[15;4HYes,\x1b[1CI\x1b[1Ctrust\x1b[1Cthis\x1b[1Cfolder" +
	"\x1b[17;2Henter\x1b[1Cto\x1b[1Cconfirm\x1b[1C·\x1b[1Cesc\x1b[1Cto\x1b[1Ccancel\x1b[>0q\x1b[?u\x1b[m"

func TestSendLeavesTheTrustQuestionToTheUser(t *testing.T) {
	terminalID := domain.AgentTerminalID("task")
	sessions := fakeSessions{terminalID: {ID: "1", ProviderIdentifier: "claude-code", ProviderSessionIdentifier: "s1"}}
	cases := map[string]struct {
		printed string
		asks    bool
	}{
		"asked":             {printed: trustQuestion, asks: true},
		"answered":          {printed: trustQuestion + strings.Repeat("Welcome to Claude Code ", 10), asks: false},
		"no question asked": {printed: "Welcome to Claude Code", asks: false},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			terminal := &rewindTerminal{printed: testCase.printed}
			service := NewService(sessions, fakeTranscripts{}, terminal, fakeWorktrees{}, nil)
			conversation, err := service.Conversation("task", terminalID, "empty:1")
			if err != nil {
				t.Fatal(err)
			}
			if conversation.AsksForTrust != testCase.asks {
				t.Fatalf("AsksForTrust = %v, want %v", conversation.AsksForTrust, testCase.asks)
			}
			err = service.Send("task", terminalID, "review this")
			if (err != nil) != testCase.asks {
				t.Fatalf("Send() error = %v", err)
			}
			if testCase.asks && len(terminal.writes) != 0 {
				t.Fatalf("typed %q into the question", terminal.writes)
			}
		})
	}
}
