package conversations

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

// trustQuestion is what Claude Code prints on Windows, where the cursor moves
// in place of the spaces and the line breaks.
const trustQuestion = "\x1b[1m\x1b[3;2HAccessing\x1b[1Cworkspace:\x1b[m\x1b[14;2H❯\x1b[1CNo,\x1b[1Cexit\x1b[m" +
	"\x1b[15;4HYes,\x1b[1CI\x1b[1Ctrust\x1b[1Cthis\x1b[1Cfolder" +
	"\x1b[17;2Henter\x1b[1Cto\x1b[1Cconfirm\x1b[1C·\x1b[1Cesc\x1b[1Cto\x1b[1Ccancel\x1b[>0q\x1b[?u\x1b[m"

// trustQuestionOnMacOS is what Claude Code prints on macOS: its "\r\n" reach
// the terminal as "\r\r\n", which must not clear the lines they end.
const trustQuestionOnMacOS = "\x1b[2G\x1b[1mAccessing\x1b[12Gworkspace:\x1b[22m\r\r\n\r\r\n" +
	"\x1b[2G\x1b[38;2;76;76;238m❯\x1b[4GNo,\x1b[8Gexit\x1b[39m\r\r\n" +
	"\x1b[4GYes,\x1b[9GI\x1b[11Gtrust\x1b[17Gthis\x1b[22Gfolder\r\r\n\r\r\n" +
	"\x1b[2Genter\x1b[8Gto\x1b[11Gconfirm\x1b[19G·\x1b[21Gesc\x1b[25Gto\x1b[28Gcancel\x1b[39m\r\r\n" +
	"\x1b[1C\x1b[4A\x1b[>0q\x1b[?u\x1b]7501;?\x07\x1b[c"

// trustQuestionOfARepository is how newer versions of Claude Code ask it.
const trustQuestionOfARepository = "\x1b[1mTrust\x1b[1Cthis\x1b[1Crepository?\x1b[22m\r\r\n\r\r\n" +
	"\x1b[2G❯\x1b[4GNo,\x1b[8Gexit\r\r\n" +
	"\x1b[4GYes,\x1b[9GI\x1b[11Gtrust\x1b[17Gthis\x1b[22Grepository\r\r\n\r\r\n" +
	"\x1b[2Genter\x1b[8Gto\x1b[11Gconfirm\x1b[19G·\x1b[21Gesc\x1b[25Gto\x1b[28Gcancel\r\r\n"

func TestSendLeavesTheTrustQuestionToTheUser(t *testing.T) {
	terminalID := domain.AgentTerminalID("task")
	sessions := fakeSessions{terminalID: {ID: "1", ProviderIdentifier: "claude-code", ProviderSessionIdentifier: "s1"}}
	cases := map[string]struct {
		printed string
		asks    bool
	}{
		"asked":                  {printed: trustQuestion, asks: true},
		"asked on macOS":         {printed: trustQuestionOnMacOS, asks: true},
		"asked for a repository": {printed: trustQuestionOfARepository, asks: true},
		"answered":               {printed: trustQuestion + strings.Repeat("Welcome to Claude Code ", 10), asks: false},
		"no question asked":      {printed: "Welcome to Claude Code", asks: false},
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

func TestSendLeavesTheTrustQuestionOfAResumedConversation(t *testing.T) {
	terminalID := domain.AgentTerminalID("task")
	started := time.Now()
	path := filepath.Join(t.TempDir(), "s1.jsonl")
	if err := os.WriteFile(path, []byte(claudeTranscript), 0o644); err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		written time.Time
		asks    bool
	}{
		"transcript of the earlier run": {written: started.Add(-time.Hour), asks: true},
		"question quoted since":         {written: started.Add(time.Minute), asks: false},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			if err := os.Chtimes(path, testCase.written, testCase.written); err != nil {
				t.Fatal(err)
			}
			terminal := &rewindTerminal{printed: trustQuestion}
			sessions := fakeSessions{terminalID: {
				ID: "1", ProviderIdentifier: "claude-code", ProviderSessionIdentifier: "s1", StartedAt: started,
			}}
			service := NewService(sessions, fakeTranscripts{"s1": path}, terminal, fakeWorktrees{}, nil)
			conversation, err := service.Conversation("task", terminalID, "")
			if err != nil {
				t.Fatal(err)
			}
			again, err := service.Conversation("task", terminalID, conversation.Revision)
			if err != nil {
				t.Fatal(err)
			}
			if conversation.AsksForTrust != testCase.asks || again.AsksForTrust != testCase.asks {
				t.Fatalf("AsksForTrust = %v then %v, want %v", conversation.AsksForTrust, again.AsksForTrust, testCase.asks)
			}
			if err := service.Send("task", terminalID, "review this"); (err != nil) != testCase.asks {
				t.Fatalf("Send() error = %v", err)
			}
		})
	}
}

func TestTrustFolderAnswersYesWhereverTheArrowIs(t *testing.T) {
	terminalID := domain.AgentTerminalID("task")
	arrowOnYes := "Trust this repository?\r\n  No, exit\r\n❯ Yes, I trust this repository\r\nenter to confirm · esc to cancel"
	cases := map[string]struct {
		printed string
		typed   []string
	}{
		"on no":             {printed: trustQuestionOfARepository, typed: []string{downKey, enterKey}},
		"on no, on Windows": {printed: trustQuestion, typed: []string{downKey, enterKey}},
		"on yes":            {printed: arrowOnYes, typed: []string{enterKey}},
		"not seen":          {printed: "Yes, I trust this folder"},
		"redrawn alone":     {printed: trustQuestionOfARepository + "❯"},
		"no question":       {printed: "❯ No, exit"},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			terminal := &rewindTerminal{printed: testCase.printed}
			sessions := fakeSessions{terminalID: {ID: "1", ProviderIdentifier: "claude-code", ProviderSessionIdentifier: "s1"}}
			err := NewService(sessions, fakeTranscripts{}, terminal, fakeWorktrees{}, nil).TrustFolder("task", terminalID)
			if (err == nil) != (len(testCase.typed) > 0) || !slices.Equal(terminal.writes, testCase.typed) {
				t.Fatalf("typed %q, %v, want %q", terminal.writes, err, testCase.typed)
			}
		})
	}
}

func TestAwaitedAnswersGathersEveryWayToAsk(t *testing.T) {
	terminalID := domain.AgentTerminalID("task")
	sessions := fakeSessions{terminalID: {ID: "1", ProviderIdentifier: "claude-code", ProviderSessionIdentifier: "s1"}}
	awaited := func(printed string) []AwaitedAnswer {
		service := NewService(sessions, fakeTranscripts{}, &rewindTerminal{printed: printed}, fakeWorktrees{}, nil)
		UseRunningAgents(service, fakeRunningAgents{terminalID: "task"})
		answers, err := service.AwaitedAnswers()
		if err != nil {
			t.Fatal(err)
		}
		return answers
	}
	if answers := awaited("Welcome"); len(answers) != 0 {
		t.Fatalf("answers = %+v, want none", answers)
	}
	if answers := awaited(trustQuestionOfARepository); len(answers) != 1 || !answers[0].AsksForTrust || answers[0].TaskID != "task" {
		t.Fatalf("answers = %+v, want the question about the folder", answers)
	}
	if answers := awaited(modelSwitchMenu); len(answers) != 1 || answers[0].Menu == nil {
		t.Fatalf("answers = %+v, want the menu", answers)
	}
}
