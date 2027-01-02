package cli

import (
	"context"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

// fakeTaskAgents lists, at each call, the next state of the agents.
type fakeTaskAgents struct {
	TaskAgents
	states [][]TaskAgent
	from   Sender
	sentTo string
	sent   string
}

func (fake *fakeTaskAgents) List(domain.Task) ([]TaskAgent, error) {
	current := fake.states[0]
	if len(fake.states) > 1 {
		fake.states = fake.states[1:]
	}
	return current, nil
}

func (fake *fakeTaskAgents) Messages(TaskAgent) ([]AgentMessage, bool, error) {
	return []AgentMessage{{Role: "user", Text: "Fix it"}, {Role: "assistant", Text: "Done"}}, true, nil
}

func (fake *fakeTaskAgents) Screen(TaskAgent) (string, error) { return "Allow this command?", nil }

func (fake *fakeTaskAgents) Send(from Sender, agent TaskAgent, message string, _ bool) error {
	fake.from, fake.sentTo, fake.sent = from, agent.TerminalID, message
	return nil
}

func agentCommands(fake *fakeTaskAgents) *commands {
	operation := newCommands(Ports{
		Callers:    trustingCallers{},
		Tasks:      fakeTasks{tasks: []domain.Task{{ID: "login-task", Title: "login"}}},
		TaskAgents: fake,
	})
	operation.waiting = waitTiming{pollInterval: time.Millisecond, settled: 20 * time.Millisecond, started: 40 * time.Millisecond}
	return operation
}

func agentState(terminalID string, status domain.TaskStatus) TaskAgent {
	return TaskAgent{TaskID: "login-task", TerminalID: terminalID, Running: true, Status: status}
}

func TestTaskWait(t *testing.T) {
	completed := []TaskAgent{agentState("first", domain.TaskStatusCompleted)}
	running := []TaskAgent{agentState("first", domain.TaskStatusRunning)}
	asking := []TaskAgent{agentState("first", domain.TaskStatusWaitingForInput)}
	asking[0].AsksUser = true
	cases := []struct {
		name     string
		states   [][]TaskAgent
		status   domain.TaskStatus
		timedOut bool
		screen   string
	}{
		// The status of the previous turn stays until the agent takes the message.
		{"an agent just written to", [][]TaskAgent{completed, completed, running, running, completed}, domain.TaskStatusCompleted, false, ""},
		{"an agent already done", [][]TaskAgent{completed}, domain.TaskStatusCompleted, false, ""},
		{"a request", [][]TaskAgent{running, asking}, domain.TaskStatusWaitingForInput, false, "Allow this command?"},
		{"still at work", [][]TaskAgent{running}, domain.TaskStatusRunning, true, ""},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fake := &fakeTaskAgents{states: testCase.states}
			result, err := agentCommands(fake).run(context.Background(), Invocation{Arguments: []string{"task", "wait", "login", "--timeout", "300ms"}})
			if err != nil {
				t.Fatal(err)
			}
			report := result.(agentReport)
			if report.Status != testCase.status || report.TimedOut != testCase.timedOut || report.Screen != testCase.screen || len(fake.states) != 1 {
				t.Fatalf("report = %+v, %d states left", report, len(fake.states))
			}
			if len(report.Messages) != 1 || report.Messages[0].Text != "Done" {
				t.Fatalf("messages = %+v", report.Messages)
			}
		})
	}
}

func TestTaskSendChoosesTheAgent(t *testing.T) {
	first, second := agentState("first", domain.TaskStatusCompleted), agentState("second", domain.TaskStatusCompleted)
	stopped := first
	stopped.Running = false
	cases := []struct {
		name      string
		agents    []TaskAgent
		arguments []string
		sentTo    string
	}{
		{"the only one that runs", []TaskAgent{stopped, second}, []string{"login", "--message", "hi"}, "second"},
		{"the one named", []TaskAgent{first, second}, []string{"login", "--message", "hi", "--terminal", "first"}, "first"},
		{"several run", []TaskAgent{first, second}, []string{"login", "--message", "hi"}, ""},
		{"the other one of its own task", []TaskAgent{first, agentState("bot", domain.TaskStatusRunning)}, []string{"login", "--message", "hi"}, "first"},
		{"itself", []TaskAgent{agentState("bot", domain.TaskStatusRunning)}, []string{"login", "--message", "hi"}, ""},
		{"no task named", []TaskAgent{first}, []string{"--message", "hi"}, ""},
		{"nothing to say", []TaskAgent{first}, []string{"login"}, ""},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			fake := &fakeTaskAgents{states: [][]TaskAgent{testCase.agents}}
			_, err := agentCommands(fake).run(context.Background(), Invocation{
				Arguments: append([]string{"task", "send"}, testCase.arguments...), TaskID: "bot-task", AgentID: "bot",
			})
			if fake.sentTo != testCase.sentTo || (err == nil) != (testCase.sentTo != "") {
				t.Fatalf("sent to %q, %v", fake.sentTo, err)
			}
			if err == nil && (fake.sent != "hi" || fake.from != Sender{TaskID: "bot-task", AgentID: "bot"}) {
				t.Fatalf("sent %q from %+v", fake.sent, fake.from)
			}
		})
	}
}
