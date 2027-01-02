package sandboxexits

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/database"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

type recordedAgents struct {
	mutex   sync.Mutex
	waiting []bool
}

func (agents *recordedAgents) SetWaiting(_ string, _ string, waiting bool) {
	agents.mutex.Lock()
	defer agents.mutex.Unlock()
	agents.waiting = append(agents.waiting, waiting)
}

type oneTask struct{ task Task }

func (tasks oneTask) Find(string) (Task, error) { return tasks.task, nil }

type fixture struct {
	gatekeeper *Gatekeeper
	repository *Repository
	broker     *Broker
	agents     *recordedAgents
	worktree   string
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("agents do not leave the sandbox on Windows")
	}
	t.Setenv("SHELL", "/bin/sh")
	connection, err := database.OpenInMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = connection.Close() })
	if _, err := connection.Exec(`PRAGMA foreign_keys = OFF`); err != nil {
		t.Fatal(err)
	}
	repository, agents, worktree := NewRepository(connection), &recordedAgents{}, t.TempDir()
	gatekeeper := NewGatekeeper(repository, agents, eventbus.New())
	return fixture{
		gatekeeper: gatekeeper, repository: repository, agents: agents, worktree: worktree,
		broker: NewBroker(gatekeeper, oneTask{Task{ID: "task", Title: "Task", ProjectID: "project", WorktreePath: worktree}}),
	}
}

func (fixture fixture) request(command string) Request {
	return Request{TaskID: "task", TerminalID: "agent", Command: command, Directory: fixture.worktree, Reason: "tests"}
}

// answer runs a command and answers the request it makes.
func (fixture fixture) answer(t *testing.T, command string, decision Decision) (Result, error) {
	t.Helper()
	type outcome struct {
		result Result
		err    error
	}
	ended := make(chan outcome, 1)
	go func() {
		result, err := fixture.broker.Run(context.Background(), fixture.request(command))
		ended <- outcome{result, err}
	}()
	deadline := time.After(10 * time.Second)
	for {
		if pending := fixture.gatekeeper.Pending(); len(pending) == 1 {
			if err := fixture.gatekeeper.Decide(pending[0].ID, decision); err != nil {
				t.Fatal(err)
			}
			break
		}
		select {
		case early := <-ended:
			t.Fatalf("ended without asking: %+v", early)
		case <-deadline:
			t.Fatal("the user was not asked")
		case <-time.After(time.Millisecond):
		}
	}
	got := <-ended
	return got.result, got.err
}

// asks tells whether a command waits for the user rather than run.
func (fixture fixture) asks(t *testing.T, request Request) bool {
	t.Helper()
	fixture.gatekeeper.waitLimit = time.Millisecond
	defer func() { fixture.gatekeeper.waitLimit = answerWaitLimit }()
	_, err := fixture.broker.Run(context.Background(), request)
	if err != nil && !failures.Is(err, failures.KindDenied) {
		t.Fatal(err)
	}
	return err != nil
}

func TestADeniedCommandDoesNotRun(t *testing.T) {
	fixture := newFixture(t)
	if _, err := fixture.answer(t, "touch ran", DecisionDeny); !failures.Is(err, failures.KindDenied) {
		t.Fatalf("error = %v", err)
	}
	if !fixture.asks(t, fixture.request("touch ran")) {
		t.Error("an unanswered request ran")
	}
	if _, err := os.Stat(filepath.Join(fixture.worktree, "ran")); !os.IsNotExist(err) {
		t.Fatalf("the command ran: %v", err)
	}
	if last := fixture.agents.waiting[len(fixture.agents.waiting)-1]; last || !fixture.agents.waiting[0] {
		t.Errorf("waiting = %v", fixture.agents.waiting)
	}
}

func TestACommandAllowedOnceAsksAgain(t *testing.T) {
	fixture := newFixture(t)
	result, err := fixture.answer(t, "echo out; echo wrong >&2; exit 3", DecisionOnce)
	if err != nil || result.Output != "out\n" || !strings.Contains(result.Errors, "wrong") || result.ExitCode != 3 {
		t.Fatalf("result = %+v, %v", result, err)
	}
	if !fixture.asks(t, fixture.request("echo out; echo wrong >&2; exit 3")) {
		t.Error("the second run did not ask")
	}
}

func TestASessionAllowsTheSameCommandUntilTheAgentStops(t *testing.T) {
	fixture := newFixture(t)
	if _, err := fixture.answer(t, "echo up", DecisionSession); err != nil {
		t.Fatal(err)
	}
	if fixture.asks(t, fixture.request("echo up")) {
		t.Error("the same command asked again")
	}
	other := fixture.request("echo up")
	other.TerminalID = "another agent"
	elsewhere := fixture.request("echo up")
	elsewhere.Directory = t.TempDir()
	for name, request := range map[string]Request{"longer": fixture.request("echo up now"), "other agent": other, "other folder": elsewhere} {
		if !fixture.asks(t, request) {
			t.Errorf("%s: ran without asking", name)
		}
	}
	fixture.gatekeeper.ObserveExit("agent", "task", 0)
	if !fixture.asks(t, fixture.request("echo up")) {
		t.Error("the permission outlived the agent")
	}
}

func TestAProjectAllowsACommandUntilItIsRevoked(t *testing.T) {
	fixture := newFixture(t)
	if _, err := fixture.answer(t, "echo up", DecisionProject); err != nil {
		t.Fatal(err)
	}
	fixture.gatekeeper.ObserveExit("agent", "task", 0)
	other := fixture.request("echo up")
	other.TerminalID = "another agent"
	if fixture.asks(t, other) {
		t.Error("another agent of the project was asked")
	}
	grants, err := fixture.repository.Grants()
	if err != nil || len(grants) != 1 || grants[0].Command != "echo up" || grants[0].Directory != "." {
		t.Fatalf("grants = %+v, %v", grants, err)
	}
	if err := fixture.repository.DeleteGrant(grants[0].ID); err != nil {
		t.Fatal(err)
	}
	if !fixture.asks(t, other) {
		t.Error("a revoked command ran")
	}
}

func TestACommandThatHidesTextIsRefused(t *testing.T) {
	fixture := newFixture(t)
	for _, command := range []string{"", "echo \u202etxt", "echo a\rrm b", "echo \x1b[8mhidden", "echo \u200bx"} {
		if _, err := fixture.broker.Run(context.Background(), fixture.request(command)); !failures.Is(err, failures.KindInvalidInput) {
			t.Errorf("%q: error = %v", command, err)
		}
	}
	outside := fixture.request("echo up")
	outside.TaskID = ""
	if _, err := fixture.broker.Run(context.Background(), outside); !failures.Is(err, failures.KindInvalidInput) {
		t.Errorf("without a task: %v", err)
	}
}

func TestALongCommandStopsWithWhatItStarted(t *testing.T) {
	newFixture(t)
	started := time.Now()
	result, err := execute(context.Background(), "echo begun; sleep 30", t.TempDir(), 300*time.Millisecond)
	if err != nil || !result.TimedOut || time.Since(started) > 10*time.Second {
		t.Fatalf("result = %+v, %v", result, err)
	}
	if boundedTimeout(0) != defaultTimeout || boundedTimeout(time.Hour) != maximumTimeout {
		t.Error("the timeout is not bounded")
	}
}

func TestTheEndOfALongOutputIsKept(t *testing.T) {
	stream := &endOfStream{limit: 5}
	_, _ = stream.Write([]byte("abc"))
	_, _ = stream.Write([]byte("defgh"))
	if string(stream.content) != "defgh" || !stream.truncated {
		t.Fatalf("kept %q", stream.content)
	}
}

// What is asked without an agent shows no agent waiting, and is never allowed
// for later.
func TestAnActionIsConfirmedEachTime(t *testing.T) {
	fixture := newFixture(t)
	for _, testCase := range []struct {
		decision Decision
		agrees   bool
	}{{DecisionOnce, true}, {DecisionDeny, false}, {DecisionProject, false}, {DecisionSession, false}, {DecisionOnce, true}} {
		ended := make(chan error, 1)
		go func() {
			ended <- fixture.broker.Confirm(context.Background(), Exit{Action: ActionHook, Subject: "shop", Command: "make", Grantable: true})
		}()
		for len(fixture.gatekeeper.Pending()) == 0 {
			time.Sleep(time.Millisecond)
		}
		pending := fixture.gatekeeper.Pending()[0]
		if pending.Grantable {
			t.Error("it can be allowed for later")
		}
		if err := fixture.gatekeeper.Decide(pending.ID, testCase.decision); err != nil {
			t.Fatal(err)
		}
		if err := <-ended; (err == nil) != testCase.agrees {
			t.Errorf("%s: %v", testCase.decision, err)
		}
	}
	if len(fixture.agents.waiting) != 0 {
		t.Errorf("an agent waits: %v", fixture.agents.waiting)
	}
	if err := fixture.broker.Confirm(context.Background(), Exit{Action: ActionHook, Command: "a\u202eb"}); !failures.Is(err, failures.KindInvalidInput) {
		t.Errorf("hidden text: %v", err)
	}
}
