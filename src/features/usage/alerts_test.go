package usage

import (
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

func TestConsumersOfNamesTheConversationsThatSpendTheMost(t *testing.T) {
	now := time.Date(2026, 12, 16, 15, 0, 0, 0, time.UTC)
	answerOf := func(conversation string, minutesAgo int, cost float64) answer {
		return answer{at: now.Add(-time.Duration(minutesAgo) * time.Minute), conversation: conversation, folder: "/work/" + conversation, cost: cost}
	}
	answers := []answer{
		answerOf("old", 90, 50),
		answerOf("login", 50, 6),
		answerOf("tests", 40, 2.5),
		answerOf("login", 20, 6),
		answerOf("typo", 10, 0.5),
	}
	titles := map[string]conversationTitle{"login": {text: "Refactor the login"}}

	consumers := consumersOf(answers, titles, now.Add(-time.Hour), now, 3)
	if len(consumers) != 2 {
		t.Fatalf("consumers %+v, want login and tests", consumers)
	}
	if consumers[0].Title != "Refactor the login" || consumers[0].Share != 0.8 || consumers[0].PercentagePerHour != 4 {
		t.Fatalf("first consumer %+v", consumers[0])
	}
	if consumers[1].Title != "tests" {
		t.Fatalf("a conversation without a title takes the name of its folder: %+v", consumers[1])
	}
}

func TestAlertLevel(t *testing.T) {
	limitAt := time.Now()
	report := func(rate float64, limit bool, atReset float64) WindowReport {
		projection := &Projection{RatePerHour: rate, PercentageAtReset: atReset}
		if limit {
			projection.LimitAt = &limitAt
		}
		return WindowReport{Projection: projection}
	}
	tests := []struct {
		name      string
		report    WindowReport
		threshold float64
		want      string
	}{
		{"limit reached", report(10, true, 100), 100, AlertLevelLimit},
		{"limit reached, lower threshold", report(10, true, 100), 80, AlertLevelLimit},
		{"threshold reached", report(10, false, 85), 80, AlertLevelThreshold},
		{"threshold of 100 waits for the limit", report(10, false, 95), 100, ""},
		{"slow pace", report(1, true, 100), 100, ""},
		{"no projection", WindowReport{}, 100, ""},
	}
	for _, test := range tests {
		if got := alertLevel(test.report, test.threshold); got != test.want {
			t.Errorf("%s: got %q, want %q", test.name, got, test.want)
		}
	}
}

func TestAnAlertWarnsOnceAWindowAndLevel(t *testing.T) {
	service := NewService(NewTracker(nil, nil, ""), nil)
	resetsAt := time.Date(2026, 12, 16, 18, 0, 0, 0, time.UTC)
	if !service.firstAlert(WindowFiveHour, AlertLevelThreshold, resetsAt) {
		t.Fatal("the first alert was not given")
	}
	if service.firstAlert(WindowFiveHour, AlertLevelThreshold, resetsAt) {
		t.Fatal("the same alert was given twice")
	}
	if !service.firstAlert(WindowFiveHour, AlertLevelLimit, resetsAt) {
		t.Fatal("the limit did not warn after the threshold")
	}
	if !service.firstAlert(WindowFiveHour, AlertLevelThreshold, resetsAt.Add(5*time.Hour)) {
		t.Fatal("the next window did not warn")
	}
}

func TestAlertSettingsRefuseALowThreshold(t *testing.T) {
	service := NewService(NewTracker(nil, nil, ""), nil)
	if err := service.SetAlertSettings(AlertSettings{FiveHour: true, Threshold: 20}); err == nil {
		t.Fatal("a threshold of 20% was accepted")
	}
	if got := service.AlertSettings(); got != defaultAlertSettings {
		t.Fatalf("settings without a store = %+v, want the defaults", got)
	}
}

type fixedSessions []domain.AgentSession

func (sessions fixedSessions) ClaudeSessionsSince(time.Time) []domain.AgentSession { return sessions }

type fixedTitles map[string]string

func (titles fixedTitles) TaskTitle(taskID string) string { return titles[taskID] }

func (titles fixedTitles) TaskProject(taskID string) string { return titles[taskID+"/project"] }

func TestConsumersRunInOverdriveTakeTheTitleOfTheirTask(t *testing.T) {
	service := NewService(NewTracker(nil, nil, ""), fixedSessions{
		{TaskID: "task", TerminalID: "task:agent", ProviderSessionIdentifier: "inside"},
	})
	UseTaskTitles(service, fixedTitles{"task": "main", "task/project": "overdrive"})
	consumers := []Consumer{
		{Conversation: "inside", Title: "Jump back in", Project: "worktree"},
		{Conversation: "outside", Title: "Elsewhere", Project: "folder"},
	}
	service.placeConsumers(consumers)
	if consumers[0].Title != "main" || consumers[0].Project != "overdrive" || consumers[0].TaskID != "task" {
		t.Fatalf("the conversation of a task = %+v", consumers[0])
	}
	if consumers[1].Title != "Elsewhere" || consumers[1].Project != "folder" || consumers[1].TaskID != "" {
		t.Fatalf("a conversation outside Overdrive = %+v", consumers[1])
	}
}
