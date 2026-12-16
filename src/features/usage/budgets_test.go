package usage

import (
	"math"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

type fakeAgents struct {
	running []RunningAgent
	stopped []string
}

func (agents *fakeAgents) RunningAgents() []RunningAgent { return agents.running }
func (agents *fakeAgents) Stop(terminalID string) error {
	agents.stopped = append(agents.stopped, terminalID)
	return nil
}

// budgetFixture checks budgets against transcripts whose answers cost $4
// each: a million tokens written to the cache for an hour with Sonnet.
type budgetFixture struct {
	t         *testing.T
	directory string
	agents    *fakeAgents
	service   *Service
	watch     *budgetWatch
	reached   []domain.BudgetReachedEvent
}

const answerDollars = 4

func newBudgetFixture(t *testing.T, settings BudgetSettings) *budgetFixture {
	fixture := &budgetFixture{t: t, directory: t.TempDir(), agents: &fakeAgents{}}
	bus := eventbus.New()
	bus.Subscribe(domain.EventBudgetReached, func(event eventbus.Event) {
		fixture.reached = append(fixture.reached, event.Payload.(domain.BudgetReachedEvent))
	})
	fixture.service = NewService(NewTracker(bus, memorySettings{}, fixture.directory), nil)
	if err := fixture.service.SetBudgetSettings(settings); err != nil {
		t.Fatal(err)
	}
	fixture.watch = newBudgetWatch(fixture.service, fixture.agents)
	return fixture
}

func (fixture *budgetFixture) spend(conversation string, times ...time.Time) {
	content := ""
	for _, at := range times {
		content += cachedLine(conversation+at.Format(time.RFC3339), at, "claude-sonnet-5-5", 1_000_000, 0, longWrites)
	}
	writeDailyTranscript(fixture.t, fixture.directory, conversation+".jsonl", content)
}

func TestBudgetStopsARunThatSpentItOnce(t *testing.T) {
	start := time.Now().Add(-time.Hour).Truncate(time.Second)
	fixture := newBudgetFixture(t, BudgetSettings{Unattended: 2 * answerDollars, StopUnattended: true})
	fixture.agents.running = []RunningAgent{{TaskID: "task", TerminalID: "terminal", Conversation: "run", StartedAt: start, Unattended: true}}

	// What the conversation spent in its earlier runs does not count.
	fixture.spend("run", start.Add(-2*time.Hour), start.Add(-time.Hour), start.Add(time.Minute))
	fixture.watch.check(fixture.service)
	if len(fixture.agents.stopped) != 0 {
		t.Fatal("stopped under its budget")
	}

	fixture.spend("run", start.Add(-2*time.Hour), start.Add(time.Minute), start.Add(2*time.Minute))
	fixture.watch.check(fixture.service)
	fixture.watch.check(fixture.service)
	if len(fixture.agents.stopped) != 1 || len(fixture.reached) != 1 || !fixture.reached[0].Stopped || math.Abs(fixture.reached[0].Spent-2*answerDollars) > 0.01 {
		t.Fatalf("stopped %v, reached %+v", fixture.agents.stopped, fixture.reached)
	}
}

func TestBudgetOnlyWarnsWhenAsked(t *testing.T) {
	start := time.Now().Add(-time.Hour).Truncate(time.Second)
	fixture := newBudgetFixture(t, BudgetSettings{Unattended: answerDollars})
	fixture.agents.running = []RunningAgent{{TaskID: "task", TerminalID: "terminal", Conversation: "run", StartedAt: start, Unattended: true}}
	fixture.spend("run", start.Add(time.Minute))
	fixture.watch.check(fixture.service)
	if len(fixture.agents.stopped) != 0 || len(fixture.reached) != 1 || fixture.reached[0].Stopped {
		t.Fatalf("stopped %v, reached %+v", fixture.agents.stopped, fixture.reached)
	}
}

func TestBudgetOfATaskCountsItsConversationsAndNeverStopsIt(t *testing.T) {
	start := time.Now().Add(-time.Hour).Truncate(time.Second)
	fixture := newBudgetFixture(t, BudgetSettings{Task: 2 * answerDollars, StopUnattended: true})
	ledger, connection := openLedger(t)
	UseLedger(fixture.service, ledger)
	addTask(t, connection, "task", domain.TaskKindWorktree, start)
	addSession(t, connection, "earlier", "task", "earlier", domain.AgentWorkUser)
	addSession(t, connection, "current", "task", "current", domain.AgentWorkUser)
	fixture.agents.running = []RunningAgent{
		{TaskID: "task", TerminalID: "one", Conversation: "current", StartedAt: start},
		{TaskID: "task", TerminalID: "two", Conversation: "earlier", StartedAt: start},
	}
	fixture.spend("earlier", start.Add(time.Minute))
	fixture.watch.check(fixture.service)
	if len(fixture.reached) != 0 {
		t.Fatalf("reached = %+v under the budget", fixture.reached)
	}

	fixture.spend("current", start.Add(2*time.Minute))
	fixture.watch.check(fixture.service)
	fixture.watch.check(fixture.service)
	if len(fixture.reached) != 1 || len(fixture.agents.stopped) != 0 {
		t.Fatalf("reached %+v, stopped %v, want one warning", fixture.reached, fixture.agents.stopped)
	}

	fixture.spend("current", start.Add(2*time.Minute), start.Add(3*time.Minute), start.Add(4*time.Minute))
	fixture.watch.check(fixture.service)
	if len(fixture.reached) != 2 {
		t.Fatalf("reached = %+v, want a warning at twice the budget", fixture.reached)
	}
}

func TestBudgetOfATaskStaysQuietAboutWhatItSpentBefore(t *testing.T) {
	start := time.Now().Add(-time.Minute).Truncate(time.Second)
	fixture := newBudgetFixture(t, BudgetSettings{Task: answerDollars})
	fixture.agents.running = []RunningAgent{{TaskID: "task", TerminalID: "one", Conversation: "resumed", StartedAt: start, Main: true}}
	fixture.spend("resumed", start.Add(-2*time.Hour), start.Add(-time.Hour))
	fixture.watch.check(fixture.service)
	if len(fixture.reached) != 0 {
		t.Fatalf("reached = %+v, want nothing for an earlier spending", fixture.reached)
	}
}
