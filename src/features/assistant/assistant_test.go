package assistant

import (
	"context"
	"runtime"
	"strings"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

func TestParseAnswer(t *testing.T) {
	cases := []struct {
		name        string
		reply       string
		explanation string
		script      string
	}{
		{"code block", "Installs.\n\n```sh\nnpm ci\n```\n", "Installs.", "npm ci"},
		{"last block wins", "Before:\n```\nold\n```\nAfter:\n```\nnew\n```\nDone.", "Before:\n```\nold\n```\nAfter:\n\nDone.", "new"},
		{"question", "Which package manager?", "Which package manager?", ""},
		{"windows line endings", "```powershell\r\nnpm ci\r\n```", "", "npm ci"},
		{"backticks inside", "```sh\necho '```'\n```", "", "echo '```'"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			answer := parseAnswer(testCase.reply)
			if answer.Explanation != testCase.explanation || answer.Script != testCase.script {
				t.Fatalf("parseAnswer() = %q, %q", answer.Explanation, answer.Script)
			}
		})
	}
}

type fakeAgents struct{ arguments []string }

func (agents fakeAgents) Command(string) (Command, error) {
	return Command{AgentName: "Fake", Arguments: agents.arguments}, nil
}

func TestAskGivesTheQuestionOnTheStandardInput(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs cat")
	}
	service := NewService(fakeAgents{arguments: []string{"cat"}}, nil)

	answer, err := service.Ask(context.Background(), Request{Kind: KindWorktreeHook, Question: "copy the env file"})
	if err != nil {
		t.Fatal(err)
	}

	for _, expected := range []string{"OVERDRIVE_WORKTREE_PATH", "copy the env file"} {
		if !strings.Contains(answer.Explanation, expected) {
			t.Fatalf("the prompt misses %q: %q", expected, answer.Explanation)
		}
	}
}

func TestAskNeedsAQuestion(t *testing.T) {
	_, err := NewService(fakeAgents{}, nil).Ask(context.Background(), Request{Question: "  "})
	if !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("Ask() error = %v", err)
	}
}

func TestBuildPromptDescribesTheKind(t *testing.T) {
	cases := []struct {
		kind Kind
		want string
	}{
		{KindScript, scriptContext},
		{KindWorktreeHook, worktreeHookContext},
		{KindRunCommand, runCommandContext},
	}
	for _, testCase := range cases {
		prompt := buildPrompt(Request{Kind: testCase.kind, Question: "start it"}, "linux", true)
		if !strings.HasPrefix(prompt, testCase.want) {
			t.Errorf("the prompt of %s starts with %q", testCase.kind, prompt[:40])
		}
	}
}
