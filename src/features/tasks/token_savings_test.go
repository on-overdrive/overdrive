package tasks

import (
	"reflect"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
)

type fakeConversations struct {
	state ConversationState
	// unknown makes the records unreadable, as for a custom agent.
	unknown bool
}

func (fake fakeConversations) Conversation(string, string) (ConversationState, bool) {
	return fake.state, !fake.unknown
}

func (fake fakeConversations) Digest(string, string) (string, bool) {
	return "**User:** fix the bug", !fake.unknown
}

// endedTask creates a task whose agent ran and ended.
func endedTask(t *testing.T, environment testEnvironment, conversations fakeConversations) domain.Task {
	t.Helper()
	environment.orchestrator.dependencies.Conversations = conversations
	task, _ := environment.orchestrator.Create(CreateRequest{ProjectID: "project", Title: "Fresh", ProviderIdentifier: "claude-code"})
	agentTerminal := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool { return environment.terminals.IsRunning(agentTerminal) })
	_ = environment.terminals.Close(agentTerminal)
	environment.orchestrator.ObserveExit(agentTerminal, task.ID, 0)
	return task
}

func TestWeighResume(t *testing.T) {
	now := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	expired := ConversationState{CacheExpiresAt: now.Add(-time.Minute), ContextTokens: 20_000}
	warmAndLarge := ConversationState{CacheExpiresAt: now.Add(time.Minute), ContextTokens: 200_000}
	cases := []struct {
		name    string
		savings TokenSavings
		state   ConversationState
		action  ResumePolicy
		expired bool
		large   bool
	}{
		{name: "nothing chosen resumes", savings: defaultTokenSavings(), state: expired, action: ResumePolicyAllow},
		{
			name:    "an expired cache warns",
			savings: TokenSavings{ExpiredCache: ResumePolicyWarn, LargeConversation: ResumePolicyAllow, LargeConversationTokens: 100_000},
			state:   expired, action: ResumePolicyWarn, expired: true,
		},
		{
			name:    "a warm cache resumes",
			savings: TokenSavings{ExpiredCache: ResumePolicyStartFresh, LargeConversation: ResumePolicyAllow, LargeConversationTokens: 100_000},
			state:   warmAndLarge, action: ResumePolicyAllow,
		},
		{
			name:    "a large conversation starts fresh",
			savings: TokenSavings{ExpiredCache: ResumePolicyWarn, LargeConversation: ResumePolicyStartFresh, LargeConversationTokens: 100_000},
			state:   warmAndLarge, action: ResumePolicyStartFresh, large: true,
		},
		{
			name:    "the strictest policy wins",
			savings: TokenSavings{ExpiredCache: ResumePolicyStartFresh, LargeConversation: ResumePolicyWarn, LargeConversationTokens: 10_000},
			state:   expired, action: ResumePolicyStartFresh, expired: true, large: true,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			cost := weighResume(testCase.savings, testCase.state, now)
			if cost.Action != testCase.action || cost.CacheExpired != testCase.expired || cost.LargeConversation != testCase.large {
				t.Fatalf("cost = %+v", cost)
			}
		})
	}
}

func TestTokenSavingsAreValidatedAndKept(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	orchestrator := environment.orchestrator
	if got := orchestrator.TokenSavings(); !reflect.DeepEqual(got, defaultTokenSavings()) {
		t.Fatalf("default savings = %+v", got)
	}
	if err := orchestrator.SetTokenSavings(TokenSavings{ExpiredCache: "sometimes", LargeConversation: ResumePolicyAllow, LargeConversationTokens: 100_000}); err == nil {
		t.Fatal("an unknown policy is refused")
	}
	if err := orchestrator.SetTokenSavings(TokenSavings{ExpiredCache: ResumePolicyAllow, LargeConversation: ResumePolicyAllow, LargeConversationTokens: 100_000, AutoCompactPercentage: 120}); err == nil {
		t.Fatal("a share above 100% is refused")
	}
	chosen := TokenSavings{ExpiredCache: ResumePolicyWarn, LargeConversation: ResumePolicyStartFresh, LargeConversationTokens: 80_000, AutoCompactPercentage: 70, LeftOutOverdriveTools: []string{"app_run"}}
	if err := orchestrator.SetTokenSavings(chosen); err != nil {
		t.Fatal(err)
	}
	if got := orchestrator.TokenSavings(); !reflect.DeepEqual(got, chosen) {
		t.Fatalf("savings = %+v, want %+v", got, chosen)
	}
}

func TestACostlyConversationStartsFreshWhenChosen(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task := endedTask(t, environment, fakeConversations{state: ConversationState{CacheExpiresAt: time.Now().Add(-time.Hour), ContextTokens: 50_000}})

	if cost := environment.orchestrator.ResumeCost(AgentStartRequest{TaskID: task.ID}); cost.Action != ResumePolicyAllow {
		t.Fatalf("cost without savings = %+v", cost)
	}
	savings := TokenSavings{ExpiredCache: ResumePolicyStartFresh, LargeConversation: ResumePolicyAllow, LargeConversationTokens: 100_000, SummarizeNewSession: true}
	if err := environment.orchestrator.SetTokenSavings(savings); err != nil {
		t.Fatal(err)
	}
	if cost := environment.orchestrator.ResumeCost(AgentStartRequest{TaskID: task.ID}); cost.Action != ResumePolicyStartFresh || !cost.CacheExpired {
		t.Fatalf("cost = %+v", cost)
	}
	if err := environment.orchestrator.Resume(task.ID); err != nil {
		t.Fatal(err)
	}

	started := environment.terminals.startedTerminals()
	if last := started[len(started)-1]; len(last.Command) != 1 {
		t.Fatalf("a new session was expected, got %q", last.Command)
	}
}

func TestTheNewSessionCarriesADigestOfTheOneItReplaces(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task := endedTask(t, environment, fakeConversations{state: ConversationState{CacheExpiresAt: time.Now().Add(time.Hour)}})

	if err := environment.orchestrator.StartAgent(AgentStartRequest{TaskID: task.ID, Resume: true, StartFresh: true}); err != nil {
		t.Fatal(err)
	}

	started := environment.terminals.startedTerminals()
	if last := started[len(started)-1]; len(last.Command) != 1 {
		t.Fatalf("a new session was expected, got %q", last.Command)
	}
	handoffs := environment.orchestrator.dependencies.Contexts.(*fakeContexts).handoffs
	if len(handoffs) != 1 || !handoffs[0].Continuation || handoffs[0].Digest != "**User:** fix the bug" {
		t.Fatalf("handoffs = %+v", handoffs)
	}
}

func TestAnAgentWhoseRecordsCannotBeReadIsJudgedByWhenItEnded(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task := endedTask(t, environment, fakeConversations{unknown: true})
	savings := TokenSavings{ExpiredCache: ResumePolicyWarn, LargeConversation: ResumePolicyWarn, LargeConversationTokens: 100_000}
	if err := environment.orchestrator.SetTokenSavings(savings); err != nil {
		t.Fatal(err)
	}
	if cost := environment.orchestrator.ResumeCost(AgentStartRequest{TaskID: task.ID}); cost.Action != ResumePolicyAllow {
		t.Fatalf("a session just ended is still cached: %+v", cost)
	}
	environment.sessions.mutex.Lock()
	longAgo := time.Now().Add(-time.Hour)
	environment.sessions.sessions[0].EndedAt = &longAgo
	environment.sessions.mutex.Unlock()
	if cost := environment.orchestrator.ResumeCost(AgentStartRequest{TaskID: task.ID}); cost.Action != ResumePolicyWarn || !cost.CacheExpired {
		t.Fatalf("cost = %+v", cost)
	}
}

func TestNeedsCompaction(t *testing.T) {
	cases := []struct {
		name  string
		state ConversationState
		want  bool
	}{
		{name: "past the share", state: ConversationState{ContextTokens: 180_000, ContextWindow: 250_000}, want: true},
		{name: "below the share", state: ConversationState{ContextTokens: 100_000, ContextWindow: 250_000}},
		{name: "an unknown window", state: ConversationState{ContextTokens: 900_000}},
	}
	for _, testCase := range cases {
		if got := needsCompaction(testCase.state, 70); got != testCase.want {
			t.Errorf("%s: needsCompaction = %v", testCase.name, got)
		}
	}
}

// Another model would send the whole conversation again, so a resumed session
// keeps the model of the work that started it.
func TestAResumedSessionKeepsItsKindOfWork(t *testing.T) {
	environment := newTestEnvironment(t, domain.ProjectConfiguration{})
	task, err := environment.orchestrator.Create(CreateRequest{
		ProjectID: "project", Title: "Nightly", ProviderIdentifier: "claude-code", Work: domain.AgentWorkSchedule,
		Model: " haiku ", Effort: "low",
	})
	if err != nil {
		t.Fatal(err)
	}
	terminalID := domain.AgentTerminalID(task.ID)
	waitFor(t, func() bool { return len(environment.orchestrator.RunningConversations()) == 1 })
	if !environment.orchestrator.RunningConversations()[0].Unattended {
		t.Fatal("the agent of a schedule works without the user")
	}
	environment.orchestrator.SetAgentStatus(task.ID, terminalID, domain.TaskStatusCompleted)
	if environment.orchestrator.RunningConversations()[0].Unattended {
		t.Fatal("what follows the first turn is asked by the user")
	}

	resume := AgentStartRequest{TaskID: task.ID, TerminalID: terminalID, Resume: true}
	chosen := domain.ModelChoice{Model: "haiku", Effort: "low"}
	if work, choice := environment.orchestrator.workOf(resume, terminalID, "claude-code"); work != domain.AgentWorkSchedule || choice != chosen {
		t.Fatalf("work of the resumed session = %q with %+v", work, choice)
	}
	if work, choice := environment.orchestrator.workOf(resume, terminalID, "codex"); work != domain.AgentWorkUser || choice != (domain.ModelChoice{}) {
		t.Fatalf("work of another agent = %q with %+v", work, choice)
	}
}
