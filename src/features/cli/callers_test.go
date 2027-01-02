package cli

import (
	"context"
	"errors"
	"testing"

	"github.com/overdrive-app/overdrive/src/domain"
)

// trustingCallers takes what a command tells of its agent for true.
type trustingCallers struct{ confined, unproven bool }

func (callers trustingCallers) Identify(claim Claim) (Caller, error) {
	return Caller{TaskID: claim.TaskID, AgentID: claim.AgentID, Proven: !callers.unproven, Confined: callers.confined}, nil
}

type recordedQuestions struct {
	asked  []Question
	answer error
}

func (questions *recordedQuestions) Ask(_ context.Context, question Question) error {
	questions.asked = append(questions.asked, question)
	return questions.answer
}

type sandboxedAgents struct {
	Agents
	sandboxed string
}

func (agents sandboxedAgents) List() []Agent {
	return []Agent{{Identifier: "claude-code", DisplayName: "Claude Code", SupportsPrompt: true}, {Identifier: "codex", DisplayName: "Codex", SupportsPrompt: true}}
}
func (agents sandboxedAgents) Sandboxed(identifier string) bool {
	return identifier == agents.sandboxed
}

type startingTasks struct {
	fakeTasks
	sandboxed bool
	started   *int
}

func (fake startingTasks) AgentRunning(string) bool        { return false }
func (fake startingTasks) StartsSandboxed(AgentStart) bool { return fake.sandboxed }
func (fake startingTasks) StartAgent(AgentStart) error     { *fake.started++; return nil }

func TestAConfinedCallerStartsNoFreerAgentAlone(t *testing.T) {
	for name, testCase := range map[string]struct {
		confined  bool
		sandboxed bool
		arguments []string
		asked     Action
		subject   string
	}{
		"start an agent":            {true, false, []string{"task", "start", "task", "--prompt", "go"}, actionAgent, "Codex"},
		"resume an agent":           {true, false, []string{"task", "resume", "task", "--prompt", "go"}, actionAgent, "Codex"},
		"start a confined agent":    {true, true, []string{"task", "start", "task", "--prompt", "go"}, "", ""},
		"from an agent without one": {false, false, []string{"task", "start", "task", "--prompt", "go"}, "", ""},
		"write to a bot":            {true, false, []string{"bot", "send", "--bot", "Ada", "--message", "go"}, actionAgent, "Ada"},
		"change a bot":              {true, false, []string{"bot", "react", "--bot", "Ada", "--on", "computer-woke", "--prompt", "go"}, actionBotReaction, "Ada"},
		"write to an unknown bot":   {true, false, []string{"bot", "send", "--bot", "ada", "--message", "go"}, actionAgent, "ada"},
	} {
		t.Run(name, func(t *testing.T) {
			started, questions := 0, &recordedQuestions{answer: errors.New("no")}
			_, err := newCommands(Ports{
				Callers: trustingCallers{confined: testCase.confined}, Questions: questions, Agents: sandboxedAgents{sandboxed: "claude-code"},
				Bots: &recordedBots{}, Tasks: startingTasks{
					fakeTasks: fakeTasks{tasks: []domain.Task{{ID: "task", ProviderIdentifier: "codex"}}}, sandboxed: testCase.sandboxed, started: &started,
				},
			}).run(context.Background(), Invocation{Arguments: testCase.arguments})
			if testCase.asked == "" {
				if len(questions.asked) != 0 || err != nil || started != 1 {
					t.Errorf("asked %+v, %v, started %d", questions.asked, err, started)
				}
				return
			}
			if len(questions.asked) != 1 || questions.asked[0].Action != testCase.asked || questions.asked[0].Subject != testCase.subject || questions.asked[0].Detail != "go" {
				t.Errorf("asked %+v", questions.asked)
			}
			if err == nil || started != 0 {
				t.Errorf("it went on: %v, started %d", err, started)
			}
		})
	}
}
