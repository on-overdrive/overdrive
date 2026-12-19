package teams

import (
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/database"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

type fakeTasks struct{ tasks []domain.Task }

func (fake fakeTasks) List() ([]domain.Task, error) { return fake.tasks, nil }
func (fake fakeTasks) Find(taskID string) (domain.Task, error) {
	for _, task := range fake.tasks {
		if task.ID == taskID {
			return task, nil
		}
	}
	return domain.Task{}, failures.New(failures.KindNotFound, "task not found")
}
func (fakeTasks) ProjectName(projectID string) string { return "project " + projectID }

type fakeAgents struct {
	working   bool
	said      SaidMessage
	unwritten bool
	// busy agents take no message yet.
	busy map[string]bool
	told map[string][]string
	// active are the agents at work, and requests what each was asked.
	active   []WorkingAgent
	requests map[string]SaidMessage
	// introductions are the events published.
	introductions []domain.AgentsIntroducedEvent
}

func (fake *fakeAgents) Working(string) bool            { return fake.working }
func (fake *fakeAgents) LastMessage(string) SaidMessage { return fake.said }
func (fake *fakeAgents) WorkingIn(domain.Task) ([]WorkingAgent, error) {
	return fake.active, nil
}
func (fake *fakeAgents) LastRequest(agent Recipient) SaidMessage {
	return fake.requests[agent.TerminalID]
}
func (fake *fakeAgents) Publish(_ string, payload any) {
	fake.introductions = append(fake.introductions, payload.(domain.AgentsIntroducedEvent))
}
func (fake *fakeAgents) CanBeTold(Recipient) bool { return !fake.unwritten }
func (fake *fakeAgents) Tell(recipient Recipient, message string) (bool, error) {
	taskID := recipient.TaskID + recipient.TerminalID
	if fake.busy[taskID] {
		return false, nil
	}
	fake.told[taskID] = append(fake.told[taskID], message)
	return true, nil
}

// newTeam returns a lead in project a, members in b and c, and a task alone.
func newTeam(t *testing.T) (*Coordinator, *fakeAgents) {
	t.Helper()
	connection, err := database.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { connection.Close() })
	listed := []domain.Task{
		{ID: "back", ProjectID: "b", Title: "Back", LeadTaskID: "lead", CreatedAt: time.Unix(2, 0)},
		{ID: "front", ProjectID: "c", Title: "Front", LeadTaskID: "lead", CreatedAt: time.Unix(3, 0)},
		{ID: "lead", ProjectID: "a", Title: "Ticket", CreatedAt: time.Unix(1, 0)},
		{ID: "alone", ProjectID: "a", Title: "Alone", Branch: "main", CreatedAt: time.Unix(4, 0)},
	}
	if _, err := connection.Exec(`INSERT INTO projects (id, name, path, base_branch, created_at) VALUES ('p', 'p', '/p', 'main', '')`); err != nil {
		t.Fatal(err)
	}
	for _, task := range listed {
		if _, err := connection.Exec(`INSERT INTO tasks (id, project_id, title, branch, worktree_path, start_point, provider_identifier, status, created_at, updated_at)
			VALUES (?, 'p', ?, '', '', '', '', '', '', '')`, task.ID, task.Title); err != nil {
			t.Fatal(err)
		}
	}
	agents := &fakeAgents{busy: map[string]bool{}, told: map[string][]string{}, requests: map[string]SaidMessage{}}
	return NewCoordinator(NewRepository(connection), fakeTasks{tasks: listed}, agents, agents), agents
}

func mustDeliver(t *testing.T, coordinator *Coordinator) {
	t.Helper()
	if err := coordinator.deliver(); err != nil {
		t.Fatal(err)
	}
}

func TestASignalWakesTheAgentsThatWaitForIt(t *testing.T) {
	coordinator, agents := newTeam(t)
	wait, err := coordinator.Wait("front", "", "client-generated", false)
	if err != nil || !wait.WillBeTold || wait.Signal != nil {
		t.Fatalf("Wait() = %+v, %v", wait, err)
	}
	team, err := coordinator.Team("back")
	if err != nil || len(team.Members) != 3 || !team.Members[0].Lead || team.Members[0].TaskID != "lead" || len(team.Members[2].WaitsFor) != 1 {
		t.Fatalf("Team() = %+v, %v", team, err)
	}

	agents.busy["front"] = true
	if _, err := coordinator.Raise("back", "Client-Generated", "version 2.4.0", false); err != nil {
		t.Fatal(err)
	}
	mustDeliver(t, coordinator)
	if len(agents.told) != 0 {
		t.Fatalf("a busy agent was told %v", agents.told)
	}
	agents.busy["front"] = false
	mustDeliver(t, coordinator)
	mustDeliver(t, coordinator)
	if told := agents.told["front"]; len(told) != 1 || !strings.Contains(told[0], "is ready") || !strings.Contains(told[0], "version 2.4.0") || !strings.Contains(told[0], "not from the user") {
		t.Fatalf("front was told %q, want the signal once", told)
	}
	if len(agents.told) != 1 {
		t.Fatalf("told = %v, want only the agent that waits", agents.told)
	}
}

func TestWaitReturnsASignalAlreadyRaisedUnlessTheNextIsAsked(t *testing.T) {
	coordinator, agents := newTeam(t)
	if _, err := coordinator.Raise("back", "build", "broken", true); err != nil {
		t.Fatal(err)
	}
	wait, err := coordinator.Wait("front", "", "build", false)
	if err != nil || wait.WillBeTold || wait.Signal == nil || !wait.Signal.Failed || wait.Signal.FromTaskID != "back" {
		t.Fatalf("Wait() = %+v, %v", wait, err)
	}
	if wait, err = coordinator.Wait("front", "", "build", true); err != nil || !wait.WillBeTold {
		t.Fatalf("Wait(next) = %+v, %v", wait, err)
	}
	agents.unwritten = true
	if wait, err = coordinator.Wait("lead", "", "other", false); err != nil || wait.WillBeTold {
		t.Fatalf("Wait() of an agent that cannot be told = %+v, %v", wait, err)
	}
}

func TestSignalsNeedATeamAndAName(t *testing.T) {
	coordinator, _ := newTeam(t)
	if _, err := coordinator.Raise("alone", "build", "", false); !failures.Is(err, failures.KindConflict) {
		t.Fatalf("Raise() without a team = %v", err)
	}
	if _, err := coordinator.Wait("front", "", "two words", false); !failures.Is(err, failures.KindInvalidInput) {
		t.Fatalf("Wait() for a bad name = %v", err)
	}
}

func TestTheLeadHearsOnceOfEachTurnOfItsMembers(t *testing.T) {
	coordinator, agents := newTeam(t)
	if _, err := coordinator.Wait("front", "", "client-generated", false); err != nil {
		t.Fatal(err)
	}
	report := func(taskID string, status domain.TaskStatus) {
		t.Helper()
		if err := coordinator.report(taskID, status); err != nil {
			t.Fatal(err)
		}
		mustDeliver(t, coordinator)
	}

	agents.said = SaidMessage{Text: "The form is ready.", Time: "1"}
	agents.working = true
	report("front", domain.TaskStatusCompleted)
	agents.working = false
	report("lead", domain.TaskStatusCompleted)
	report("alone", domain.TaskStatusCompleted)
	if len(agents.told) != 0 {
		t.Fatalf("told = %v, want nothing from an agent at work, a lead or a task alone", agents.told)
	}

	report("front", domain.TaskStatusCompleted)
	report("front", domain.TaskStatusCompleted)
	told := agents.told["lead"]
	if len(told) != 1 || !strings.Contains(told[0], "The form is ready.") || !strings.Contains(told[0], "client-generated") {
		t.Fatalf("the lead was told %q, want one report", told)
	}
	// The same words later are a new answer.
	agents.said.Time = "2"
	report("front", domain.TaskStatusCompleted)
	if len(agents.told["lead"]) != 2 {
		t.Fatalf("the lead was told %q, want the second turn too", agents.told["lead"])
	}
}

func TestALaterReportReplacesTheOneNotDelivered(t *testing.T) {
	coordinator, agents := newTeam(t)
	agents.busy["lead"] = true
	for _, said := range []SaidMessage{{Text: "first", Time: "1"}, {Text: "second", Time: "2"}} {
		agents.said = said
		if err := coordinator.report("back", domain.TaskStatusCompleted); err != nil {
			t.Fatal(err)
		}
	}
	agents.busy["lead"] = false
	mustDeliver(t, coordinator)
	if told := agents.told["lead"]; len(told) != 1 || strings.Contains(told[0], "first") || !strings.Contains(told[0], "second") {
		t.Fatalf("the lead was told %q", told)
	}
}

func TestTheAgentThatLeadsOrWaitsIsTheOneTold(t *testing.T) {
	coordinator, agents := newTeam(t)
	listed := coordinator.tasks.(fakeTasks).tasks
	listed[0].LeadTerminalID = ":second"
	if err := coordinator.report("back", domain.TaskStatusCompleted); err != nil {
		t.Fatal(err)
	}
	if _, err := coordinator.Wait("front", ":third", "build", false); err != nil {
		t.Fatal(err)
	}
	if _, err := coordinator.Raise("back", "build", "", false); err != nil {
		t.Fatal(err)
	}
	mustDeliver(t, coordinator)
	if len(agents.told) != 2 || len(agents.told["lead:second"]) != 1 || len(agents.told["front:third"]) != 1 {
		t.Fatalf("told = %v, want the second agent of the lead and the third of front", agents.told)
	}
}
