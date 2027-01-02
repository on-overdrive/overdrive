package cli

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

type creatingTasks struct {
	fakeTasks
	created *NewTask
}

func (fake creatingTasks) Create(request NewTask) (domain.Task, error) {
	*fake.created = request
	return domain.Task{ID: "new"}, nil
}

type fakeAgentList struct{ Agents }

func (fakeAgentList) List() []Agent {
	return []Agent{{Identifier: "claude-code", Installed: true, SupportsPrompt: true}}
}
func (fakeAgentList) Default() string { return "claude-code" }

type fakeBots struct{ Bots }

func (fakeBots) IsBot(taskID string) bool { return taskID == "bot-task" }

func TestATaskAnAgentCreatesJoinsItsTeam(t *testing.T) {
	created := NewTask{}
	operation := newCommands(Ports{
		Callers:  trustingCallers{},
		Agents:   fakeAgentList{},
		Bots:     fakeBots{},
		Projects: fakeProjects{projects: []domain.Project{{ID: "api-id", Name: "api"}, {ID: "web-id", Name: "web"}, {ID: "docs-id", Name: "docs"}}},
		Tasks: creatingTasks{created: &created, fakeTasks: fakeTasks{tasks: []domain.Task{
			{ID: "lead-task", ProjectID: "api-id", Kind: domain.TaskKindWorktree, Title: "Lead", Branch: "feature"},
			{ID: "member-task", ProjectID: "web-id", Kind: domain.TaskKindWorktree, Title: "Member", Branch: "feature", LeadTaskID: "lead-task", LeadTerminalID: "lead-agent"},
			{ID: "bot-task", ProjectID: "bot-id", Kind: domain.TaskKindMain, Title: "bot"},
			{ID: "main-task", ProjectID: "api-id", Kind: domain.TaskKindMain, Title: "main", Branch: "main"},
		}}},
	})
	cases := []struct {
		name, taskID string
		arguments    []string
		lead, agent  string
		branch       string
	}{
		{"from a task", "lead-task", []string{"--project", "web"}, "lead-task", "caller", "feature"},
		{"from a member", "member-task", []string{"--project", "docs"}, "lead-task", "lead-agent", "feature"},
		{"in the same project", "lead-task", []string{"--project", "api"}, "lead-task", "caller", ""},
		{"from a main workspace", "main-task", []string{"--project", "web"}, "main-task", "caller", ""},
		{"from a main workspace, in its project", "main-task", []string{"--project", "api"}, "main-task", "caller", ""},
		{"from a bot", "bot-task", []string{"--project", "web"}, "", "", ""},
		{"without an agent", "lead-task", []string{"--project", "web", "--no-agent"}, "", "", "feature"},
		{"outside a task", "", []string{"--project", "web"}, "", "", ""},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			arguments := append([]string{"task", "create", "--title", "T"}, testCase.arguments...)
			if _, err := operation.run(context.Background(), Invocation{Arguments: arguments, TaskID: testCase.taskID, AgentID: "caller"}); err != nil {
				t.Fatal(err)
			}
			if created.LeadTaskID != testCase.lead || created.LeadTerminalID != testCase.agent || created.BranchName != testCase.branch {
				t.Fatalf("created = %+v, want the lead %q, its agent %q and the branch %q", created, testCase.lead, testCase.agent, testCase.branch)
			}
		})
	}
}

// raisingTeams raises the signal after a few looks at the team.
type raisingTeams struct {
	Teams
	looks int
}

func (fake *raisingTeams) Team(string) (domain.Team, error) {
	signals := []domain.TeamSignal{{Name: "build", Message: "old"}}
	if fake.looks--; fake.looks <= 0 {
		signals = []domain.TeamSignal{{Name: "build", Message: "new", RaisedAt: time.Now().Add(time.Minute)}}
	}
	return domain.Team{Signals: signals}, nil
}

func TestTeamWaitBlocksWithATimeout(t *testing.T) {
	cases := []struct {
		name      string
		arguments []string
		message   string
	}{
		{"already raised", []string{"Build", "--timeout", "1s"}, "old"},
		{"the next one", []string{"build", "--next", "--timeout", "1s"}, "new"},
		{"never raised", []string{"other", "--timeout", "20ms"}, ""},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			operation := newCommands(Ports{
				Callers: trustingCallers{},
				Tasks:   fakeTasks{tasks: []domain.Task{{ID: "member-task", Title: "Member"}}},
				Teams:   &raisingTeams{looks: 3},
			})
			operation.waiting.pollInterval = time.Millisecond
			result, err := operation.run(context.Background(), Invocation{Arguments: append([]string{"team", "wait"}, testCase.arguments...), TaskID: "member-task"})
			if err != nil {
				t.Fatal(err)
			}
			message := ""
			if signal := result.(domain.TeamSignalWait).Signal; signal != nil {
				message = signal.Message
			}
			if message != testCase.message {
				t.Fatalf("message = %q, want %q", message, testCase.message)
			}
		})
	}
}

func TestTeamToolsTurnIntoCommands(t *testing.T) {
	cases := []struct {
		tool, arguments string
		expected        []string
	}{
		{"team_signal", `{"signal":"build","message":"broken","failed":true}`, []string{"team", "signal", "build", "--message", "broken", "--failed"}},
		{"team_wait", `{"signal":"build","next":true}`, []string{"team", "wait", "build", "--next"}},
		{"team_wait", `{"signal":"build"}`, []string{"team", "wait", "build"}},
	}
	for _, testCase := range cases {
		command, err := commandForTool(testCase.tool, json.RawMessage(testCase.arguments))
		if err != nil || !slices.Equal(command, testCase.expected) {
			t.Errorf("%s %s = %q, %v", testCase.tool, testCase.arguments, command, err)
		}
	}
}
