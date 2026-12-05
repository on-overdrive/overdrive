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
	service := NewService(fakeAgents{arguments: []string{"cat"}}, nil, nil)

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
	_, err := NewService(fakeAgents{}, nil, nil).Ask(context.Background(), Request{Question: "  "})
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
		prompt := buildPrompt(Request{Kind: testCase.kind, Question: "start it"}, "linux", true, nil)
		if !strings.HasPrefix(prompt, testCase.want) {
			t.Errorf("the prompt of %s starts with %q", testCase.kind, prompt[:40])
		}
	}
}

type fakeTerminals struct{ output TerminalOutput }

func (terminals fakeTerminals) Output(string) (TerminalOutput, error) {
	return terminals.output, nil
}

func TestAskGivesTheOutputOfTheFailedScript(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs cat")
	}
	terminals := fakeTerminals{output: TerminalOutput{Text: "Building\nError: port 8080 in use", ExitCode: 1}}
	service := NewService(fakeAgents{arguments: []string{"cat"}}, nil, terminals)

	answer, err := service.Ask(context.Background(), Request{
		Kind: KindRunCommand, Question: "fix it", Current: "mvn spring-boot:run", FailedTerminalID: "run",
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, expected := range []string{"mvn spring-boot:run", "stopped by itself with the exit code 1", "Error: port 8080 in use", failureRules} {
		if !strings.Contains(answer.Explanation+answer.Script, expected) {
			t.Fatalf("the prompt misses %q: %q", expected, answer.Explanation)
		}
	}
}

func TestAskRefusesAScriptStillRunning(t *testing.T) {
	service := NewService(fakeAgents{}, nil, fakeTerminals{output: TerminalOutput{Running: true}})

	_, err := service.Ask(context.Background(), Request{Question: "fix it", FailedTerminalID: "run"})
	if !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("Ask() error = %v", err)
	}
}

func TestDescribeFailure(t *testing.T) {
	cases := []struct {
		name    string
		kind    Kind
		failure Failure
		want    string
	}{
		{"script", KindScript, Failure{ExitCode: 2, Output: "boom"}, "it failed with the exit code 2. The end of what it printed:\n```\nboom\n```"},
		{"run command ending well", KindRunCommand, Failure{}, "stopped by itself with the exit code 0, while it should keep running. It printed nothing: its output is empty, nothing was left out."},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := describeFailure(testCase.kind, testCase.failure); !strings.HasSuffix(got, testCase.want) {
				t.Fatalf("describeFailure() = %q", got)
			}
		})
	}
}
