package babysitter

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeTasks struct{ tasks map[string]Task }

func (fake fakeTasks) Task(taskID string) (Task, bool, error) {
	task, found := fake.tasks[taskID]
	return task, found, nil
}

type fakeForge struct{ activity Activity }

func (fake *fakeForge) Activity(string, string, string) (Activity, error) { return fake.activity, nil }

type fakeAgents struct {
	mutex   sync.Mutex
	busy    bool
	refuse  bool
	prompts []string
}

func (fake *fakeAgents) Busy(string) bool { return fake.busy }
func (fake *fakeAgents) SendPrompt(_ string, prompt string) (bool, error) {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	if fake.refuse {
		return false, nil
	}
	fake.prompts = append(fake.prompts, prompt)
	return true, nil
}

type memorySettings struct {
	mutex  sync.Mutex
	values map[string]string
}

func (store *memorySettings) Get(key string) (string, bool, error) {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	value, found := store.values[key]
	return value, found, nil
}
func (store *memorySettings) Set(key string, value string) error {
	store.mutex.Lock()
	defer store.mutex.Unlock()
	store.values[key] = value
	return nil
}

type silentPublisher struct{}

func (silentPublisher) Publish(string, any) {}

// harness runs the checks of one babysat task by hand, on a clock it moves.
type harness struct {
	service *Service
	forge   *fakeForge
	agents  *fakeAgents
	clock   time.Time
	rebased rebaseResult
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	test := &harness{
		forge:   &fakeForge{activity: openPullRequest()},
		agents:  &fakeAgents{},
		clock:   time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC),
		rebased: rebaseResult{outcome: rebaseUpToDate},
	}
	tasks := fakeTasks{tasks: map[string]Task{"task": {ID: "task", WorktreePath: "/worktree", Branch: "feature"}}}
	test.service = NewService(tasks, test.forge, test.agents, &memorySettings{values: map[string]string{}}, silentPublisher{})
	test.service.now = func() time.Time { return test.clock }
	test.service.rebase = func(string, string, string) (rebaseResult, error) { return test.rebased, nil }
	// The latest commit came an hour before the clock starts.
	test.service.headTime = func(string, string) (time.Time, error) { return test.clock.Add(-time.Hour), nil }
	test.service.watches["task"] = &watch{TaskID: "task"}
	return test
}

func openPullRequest() Activity {
	return Activity{Number: 7, URL: "https://forge/pulls/7", State: PullRequestOpen, BaseBranch: "main", HeadSHA: "abcdef1234"}
}

// checkLater moves the clock past the interval and the cool-down, and checks.
func (test *harness) checkLater() {
	test.clock = test.clock.Add(10 * time.Minute)
	test.service.check("task", false)
}

func (test *harness) watch() watch {
	return *test.service.watches["task"]
}

func TestFailingChecksAreReportedOncePerCommit(t *testing.T) {
	test := newHarness(t)
	test.forge.activity.ChecksFailing = true
	test.forge.activity.FailingChecks = []Check{{Name: "lint", URL: "https://ci/lint"}}

	test.checkLater()
	test.checkLater()
	if len(test.agents.prompts) != 1 || !strings.Contains(test.agents.prompts[0], "https://ci/lint") {
		t.Fatalf("prompts = %q", test.agents.prompts)
	}
	test.forge.activity.HeadSHA = "0123456789"
	test.checkLater()
	if len(test.agents.prompts) != 2 {
		t.Fatalf("a new failing commit was not reported: %d prompts", len(test.agents.prompts))
	}
}

func TestFeedbackOlderThanTheLatestCommitIsTakenAsAnswered(t *testing.T) {
	test := newHarness(t)
	test.forge.activity.Feedback = []Feedback{
		{ID: "comment:1", Author: "reviewer", Body: "old remark", CreatedAt: test.clock.Add(-2 * time.Hour)},
		{ID: "code:2", Author: "claude[bot]", Body: "rename this", Path: "main.go", Line: 12, CreatedAt: test.clock.Add(-time.Minute)},
	}

	test.checkLater()
	if len(test.agents.prompts) != 1 {
		t.Fatalf("prompts = %q", test.agents.prompts)
	}
	sent := test.agents.prompts[0]
	if strings.Contains(sent, "old remark") || !strings.Contains(sent, "rename this") || !strings.Contains(sent, "`main.go:12`") {
		t.Fatalf("prompt = %s", sent)
	}

	test.forge.activity.Feedback = append(test.forge.activity.Feedback, Feedback{ID: "review:3", Author: "reviewer", Body: "and add a test", CreatedAt: test.clock})
	test.checkLater()
	if len(test.agents.prompts) != 2 || strings.Contains(test.agents.prompts[1], "rename this") {
		t.Fatalf("only the new feedback should be sent again: %q", test.agents.prompts)
	}
}

func TestConflictsAskTheAgentToRebase(t *testing.T) {
	test := newHarness(t)
	test.rebased = rebaseResult{outcome: rebaseConflicts, files: []string{"go.mod"}, baseSHA: "base1"}

	test.checkLater()
	if state := test.watch().State; state != "The agent works on it" {
		t.Fatalf("state = %q", state)
	}
	test.checkLater()
	if len(test.agents.prompts) != 1 || !strings.Contains(test.agents.prompts[0], "`go.mod`") {
		t.Fatalf("the same conflicts should be asked about once: %q", test.agents.prompts)
	}
}

func TestAFreshRebaseLeavesTheOldChecksAlone(t *testing.T) {
	test := newHarness(t)
	test.rebased = rebaseResult{outcome: rebaseDone}
	test.forge.activity.ChecksFailing = true
	test.forge.activity.FailingChecks = []Check{{Name: "test"}}

	test.checkLater()
	if len(test.agents.prompts) != 0 {
		t.Fatalf("the checks of the commit before the rebase were reported: %q", test.agents.prompts)
	}
}

func TestABusyAgentIsLeftAloneAndAnInstructionWaitsForIt(t *testing.T) {
	test := newHarness(t)
	test.agents.busy = true
	test.forge.activity.Feedback = []Feedback{{ID: "comment:1", Author: "reviewer", Body: "fix the typo", CreatedAt: test.clock}}
	test.checkLater()
	if len(test.agents.prompts) != 0 || test.watch().State != "Waiting for the agent to finish" {
		t.Fatalf("a busy agent was disturbed: %q, %q", test.agents.prompts, test.watch().State)
	}

	// Free, but its session must be resumed first.
	test.agents.busy, test.agents.refuse = false, true
	test.checkLater()
	if !test.watch().status(false).Waiting {
		t.Fatal("the instruction was not kept for later")
	}
	test.agents.refuse = false
	test.clock = test.clock.Add(time.Minute)
	test.service.check("task", false)
	if len(test.agents.prompts) != 1 || !strings.Contains(test.agents.prompts[0], "fix the typo") || test.watch().status(false).Waiting {
		t.Fatalf("the waiting instruction was not sent: %q", test.agents.prompts)
	}
}

func TestBabysittingStopsOnceThePullRequestIsMerged(t *testing.T) {
	test := newHarness(t)
	test.forge.activity.State = PullRequestMerged
	test.checkLater()
	if _, watched := test.service.watches["task"]; watched {
		t.Fatal("a merged pull request is still babysat")
	}
}

func TestADeletedTaskIsNoLongerBabysat(t *testing.T) {
	test := newHarness(t)
	test.service.tasks = fakeTasks{tasks: map[string]Task{}}
	test.checkLater()
	if len(test.service.Statuses()) != 0 {
		t.Fatal("a deleted task is still babysat")
	}
}

func TestWatchesSurviveARestart(t *testing.T) {
	settings := &memorySettings{values: map[string]string{}}
	tasks := fakeTasks{tasks: map[string]Task{"task": {ID: "task", WorktreePath: "/worktree", Branch: "feature"}}}
	agents := &fakeAgents{busy: true}
	first := NewService(tasks, &fakeForge{}, agents, settings, silentPublisher{})
	if _, err := first.Babysit("task"); err != nil {
		t.Fatal(err)
	}
	second := NewService(tasks, &fakeForge{}, agents, settings, silentPublisher{})
	if statuses := second.Statuses(); len(statuses) != 1 || statuses[0].TaskID != "task" {
		t.Fatalf("statuses after a restart = %+v", statuses)
	}
}

func TestNoFeedbackIsSentUntilTheOldOneIsSorted(t *testing.T) {
	test := newHarness(t)
	test.service.headTime = func(string, string) (time.Time, error) { return time.Time{}, errors.New("offline") }
	test.forge.activity.Feedback = []Feedback{{ID: "comment:1", Author: "reviewer", Body: "an old remark", CreatedAt: test.clock.Add(-48 * time.Hour)}}

	test.checkLater()
	if len(test.agents.prompts) != 0 || test.watch().Primed {
		t.Fatalf("feedback was sent before the old one was sorted: %q", test.agents.prompts)
	}
	test.service.headTime = func(string, string) (time.Time, error) { return test.clock.Add(-time.Hour), nil }
	test.checkLater()
	if len(test.agents.prompts) != 0 || !test.watch().Primed {
		t.Fatalf("feedback older than the latest commit was sent: %q", test.agents.prompts)
	}
}
