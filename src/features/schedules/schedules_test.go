package schedules

import (
	"errors"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/database"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

// monday is 2026-11-30 at 10:00.
var monday = time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)

func TestNext(t *testing.T) {
	later := monday.Add(time.Hour)
	cases := []struct {
		name       string
		recurrence Recurrence
		want       time.Time
	}{
		{"once, ahead", Recurrence{Kind: RecurrenceKindOnce, At: &later}, later},
		{"once, passed", Recurrence{Kind: RecurrenceKindOnce, At: &monday}, time.Time{}},
		{"daily, later today", Recurrence{Kind: RecurrenceKindDaily, TimeOfDay: "18:30"}, time.Date(2026, 11, 30, 18, 30, 0, 0, time.UTC)},
		{"daily, tomorrow", Recurrence{Kind: RecurrenceKindDaily, TimeOfDay: "10:00"}, time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)},
		{"weekly, another day", Recurrence{Kind: RecurrenceKindWeekly, TimeOfDay: "09:00", Weekdays: []int{3}}, time.Date(2026, 12, 2, 9, 0, 0, 0, time.UTC)},
		{"hourly, this hour", Recurrence{Kind: RecurrenceKindHourly, TimeOfDay: "00:45", EveryHours: 1}, time.Date(2026, 11, 30, 10, 45, 0, 0, time.UTC)},
		{"hourly, every three hours from 08:15", Recurrence{Kind: RecurrenceKindHourly, TimeOfDay: "08:15", EveryHours: 3}, time.Date(2026, 11, 30, 11, 15, 0, 0, time.UTC)},
		{"hourly, every twelve hours from 09:00", Recurrence{Kind: RecurrenceKindHourly, TimeOfDay: "09:00", EveryHours: 12}, time.Date(2026, 11, 30, 21, 0, 0, 0, time.UTC)},
		{"hourly, an interval that splits no day", Recurrence{Kind: RecurrenceKindHourly, TimeOfDay: "10:00", EveryHours: 5}, time.Time{}},
		{"weekly, in a week", Recurrence{Kind: RecurrenceKindWeekly, TimeOfDay: "09:00", Weekdays: []int{1}}, time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)},
	}
	for _, testCase := range cases {
		next, found := testCase.recurrence.Next(monday)
		if !next.Equal(testCase.want) || found == testCase.want.IsZero() {
			t.Errorf("%s: Next = %v %v, want %v", testCase.name, next, found, testCase.want)
		}
	}
}

type fakeTasks struct {
	requests []TaskRequest
	err      error
}

func (tasks *fakeTasks) StartTask(request TaskRequest) (string, error) {
	tasks.requests = append(tasks.requests, request)
	return "task", tasks.err
}

type everyAgent struct{}

func (everyAgent) SupportsPrompt(string) bool { return true }

func newTestService(t *testing.T, tasks TaskStarter) (*Service, *time.Time) {
	t.Helper()
	connection, err := database.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	if _, err := connection.Exec(`PRAGMA foreign_keys = OFF`); err != nil {
		t.Fatal(err)
	}
	clock := monday
	service := NewService(NewRepository(connection), tasks, everyAgent{}, nil, eventbus.New())
	service.now = func() time.Time { return clock }
	return service, &clock
}

func TestMissedRunsHappenOnce(t *testing.T) {
	tasks := &fakeTasks{}
	service, clock := newTestService(t, tasks)
	saved, err := service.Save(Schedule{
		ProjectID: "project", Title: "Audit", Prompt: "Check the dependencies", ProviderIdentifier: "claude-code",
		Recurrence: Recurrence{Kind: RecurrenceKindDaily, TimeOfDay: "11:00"},
	})
	if err != nil {
		t.Fatal(err)
	}

	*clock = monday.AddDate(0, 0, 4)
	for range 2 {
		if err := service.runDue(); err != nil {
			t.Fatal(err)
		}
	}

	if len(tasks.requests) != 1 || tasks.requests[0].Prompt != "Check the dependencies" {
		t.Fatalf("requests = %+v, want one run", tasks.requests)
	}
	found, _ := service.repository.Find(saved.ID)
	if !found.Enabled || !found.NextRunAt.After(*clock) || found.LastTaskID != "task" {
		t.Fatalf("schedule = %+v", found)
	}
}

func TestAOneTimeScheduleStopsAndKeepsItsFailure(t *testing.T) {
	tasks := &fakeTasks{err: errors.New("not a git repository")}
	service, clock := newTestService(t, tasks)
	at := monday.Add(time.Hour)
	saved, err := service.Save(Schedule{
		ProjectID: "project", Title: "Audit", Prompt: "Check", ProviderIdentifier: "claude-code",
		Recurrence: Recurrence{Kind: RecurrenceKindOnce, At: &at},
	})
	if err != nil {
		t.Fatal(err)
	}

	*clock = at
	if err := service.runDue(); err != nil {
		t.Fatal(err)
	}

	found, _ := service.repository.Find(saved.ID)
	if found.Enabled || found.NextRunAt != nil || found.LastError != "not a git repository" {
		t.Fatalf("schedule = %+v", found)
	}
}

type switchableGate struct {
	shut bool
}

func (gate *switchableGate) Paused(string) (string, bool) {
	return "the usage is high", gate.shut
}

func TestADueRunWaitsWhileTheGateIsShut(t *testing.T) {
	tasks := &fakeTasks{}
	service, clock := newTestService(t, tasks)
	gate := &switchableGate{shut: true}
	service.gate = gate
	saved, err := service.Save(Schedule{
		ProjectID: "project", Title: "Audit", Prompt: "Check the dependencies", ProviderIdentifier: "claude-code",
		Recurrence: Recurrence{Kind: RecurrenceKindDaily, TimeOfDay: "11:00"},
	})
	if err != nil {
		t.Fatal(err)
	}
	*clock = monday.AddDate(0, 0, 1)

	if err := service.runDue(); err != nil {
		t.Fatal(err)
	}
	held, _ := service.repository.Find(saved.ID)
	if len(tasks.requests) != 0 || held.LastError != "Held back while the usage is high" {
		t.Fatalf("held run: requests = %d, schedule = %+v", len(tasks.requests), held)
	}

	gate.shut = false
	if err := service.runDue(); err != nil {
		t.Fatal(err)
	}
	if len(tasks.requests) != 1 {
		t.Fatalf("requests = %d once the gate opens, want 1", len(tasks.requests))
	}
}
