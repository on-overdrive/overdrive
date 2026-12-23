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

// rewindTerminal prints the menus of /rewind as Claude Code draws them.
type rewindTerminal struct {
	recordingTerminal
	printed        string
	codeRestorable bool
}

func (terminal *rewindTerminal) Write(terminalID string, data string) error {
	switch {
	case data == enterKey && len(terminal.writes) > 0 && terminal.writes[len(terminal.writes)-1] == "/rewind":
		terminal.printed += "\x1b[2m↑/↓ to\x1b[1Cnavigate\x1b[0m"
	case strings.HasPrefix(data, upKey):
		if terminal.codeRestorable {
			terminal.printed += "1. Restore code and conversation\r\n2. Restore conversation\r\n"
		}
		terminal.printed += "Never mind"
	}
	return terminal.recordingTerminal.Write(terminalID, data)
}

func (terminal *rewindTerminal) Output(string) ([]byte, int64, error) {
	return []byte(terminal.printed), int64(len(terminal.printed)), nil
}

func TestRewindPicksTheMessageThenHowToRestore(t *testing.T) {
	testCases := []struct {
		name           string
		codeRestorable bool
		restoreCode    bool
		option         string
	}{
		{"code that cannot go back", false, true, "1"},
		{"the conversation alone", true, false, "2"},
		{"the code and the conversation", true, true, "1"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			terminalID := domain.AgentTerminalID("task")
			terminal := &rewindTerminal{codeRestorable: testCase.codeRestorable}
			sessions := fakeSessions{terminalID: {ProviderIdentifier: "claude-code", ProviderSessionIdentifier: "s1"}}
			service := NewService(sessions, fakeTranscripts{}, terminal, fakeWorktrees{}, nil)

			err := service.Rewind("task", terminalID, 2, testCase.restoreCode)

			expected := []string{"/rewind", enterKey, upKey + upKey + enterKey, testCase.option, interruptKey}
			if err != nil || !slices.Equal(terminal.writes, expected) {
				t.Fatalf("writes = %q, %v", terminal.writes, err)
			}
		})
	}
}

func TestRewindIsOnlyForClaudeCode(t *testing.T) {
	terminalID := domain.AgentTerminalID("task")
	sessions := fakeSessions{terminalID: {ProviderIdentifier: "codex"}}
	service := NewService(sessions, fakeTranscripts{}, &rewindTerminal{}, fakeWorktrees{}, nil)

	if err := service.Rewind("task", terminalID, 1, false); err == nil {
		t.Fatal("the rewind of another agent was typed")
	}
}

func TestPastConversationsListTheOthersOfTheFolderLatestFirst(t *testing.T) {
	folder := t.TempDir()
	write := func(name string, firstMessage string, age time.Duration) {
		path := filepath.Join(folder, name+".jsonl")
		line := `{"type":"user","uuid":"u","message":{"role":"user","content":"` + firstMessage + `"}}` + "\n"
		if err := os.WriteFile(path, []byte(line), 0o644); err != nil {
			t.Fatal(err)
		}
		modified := time.Now().Add(-age)
		if err := os.Chtimes(path, modified, modified); err != nil {
			t.Fatal(err)
		}
	}
	write("current", "Now", 0)
	write("old", "Fix the login", 2*time.Hour)
	write("recent", "Add the logout", time.Hour)
	terminalID := domain.AgentTerminalID("task")
	sessions := fakeSessions{terminalID: {ProviderIdentifier: "claude-code", ProviderSessionIdentifier: "current"}}
	transcripts := fakeTranscripts{"current": filepath.Join(folder, "current.jsonl")}
	service := NewService(sessions, transcripts, &recordingTerminal{}, fakeWorktrees{}, nil)

	conversations, err := service.PastConversations("task", terminalID)

	if err != nil || len(conversations) != 2 {
		t.Fatalf("conversations = %+v, %v", conversations, err)
	}
	if conversations[0].SessionIdentifier != "recent" || conversations[0].FirstMessage != "Add the logout" || conversations[1].SessionIdentifier != "old" {
		t.Fatalf("conversations = %+v", conversations)
	}
}
