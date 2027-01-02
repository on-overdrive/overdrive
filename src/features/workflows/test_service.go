package workflows

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/eventbus"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// TestedChange is the work a list of cases is written for.
type TestedChange struct {
	Title string
	// Request is what the user first asked; empty when it is not known.
	Request string
	Diff    string
	// Since is what changed since a commit; empty when it cannot be told.
	Since  string
	Commit string
	// Fingerprint differs as soon as the change does.
	Fingerprint string
}

// ErrNothingChanged tells that a task has no work to test yet.
var ErrNothingChanged = errors.New("the branch of this task has no change to test yet")

// WrittenTests is what the writer answered.
type WrittenTests struct {
	// Writer is the identifier of the agent.
	Writer string
	Reply  string
}

// TestQuestion asks an agent for the cases to test of a task.
type TestQuestion struct {
	TaskID string
	Text   string
	// Screenshots is the folder of those of the task, which may not exist.
	Screenshots string
	// Asked tells that the user wants it now: else it is refused while automatic
	// work is held back.
	Asked bool
}

// Testers write the cases to test, apart from the agent that did the work.
type Testers interface {
	// Change reads the work of a task, and what changed in it since a commit
	// when there is one. It gives ErrNothingChanged for a task without work.
	Change(ctx context.Context, taskID string, since string) (TestedChange, error)
	// Write asks an agent that changes nothing, in a conversation of its own.
	Write(ctx context.Context, question TestQuestion) (WrittenTests, error)
}

// testRun is a list being written.
type testRun struct {
	cancel      context.CancelFunc
	fingerprint string
}

// TestService keeps what the user tests of the tasks in their stages.
type TestService struct {
	repository *Repository
	testers    Testers
	publisher  eventbus.Publisher
	directory  string
	now        func() time.Time
	// changing orders the changes of the lists, and guards what follows. It is
	// taken after Service.moving, never before.
	changing sync.Mutex
	runs     map[string]*testRun
	// visits counts the times a task came or left: a run that starts late is
	// for a visit that may be over.
	visits map[string]int
	// working waits for the runs to end.
	working sync.WaitGroup
}

// NewTestService returns the lists of cases to test. The directory holds the
// screenshots.
func NewTestService(repository *Repository, testers Testers, publisher eventbus.Publisher, directory string) *TestService {
	return &TestService{
		repository: repository, testers: testers, publisher: publisher, directory: directory, now: time.Now,
		runs: map[string]*testRun{}, visits: map[string]int{},
	}
}

// UseTests has the tasks that arrive in a stage of the user get their cases,
// once at start. A list that was being written when the application closed is
// not.
func UseTests(service *Service, tests *TestService) error {
	service.moving.Lock()
	defer service.moving.Unlock()
	service.tests = tests
	return service.repository.interruptTests()
}

// StopTests stops the writers when the application closes, and waits a moment
// for their end.
func StopTests(service *Service) {
	service.moving.Lock()
	tests := service.tests
	service.moving.Unlock()
	if tests == nil {
		return
	}
	tests.changing.Lock()
	for taskID := range tests.runs {
		tests.drop(taskID)
	}
	tests.changing.Unlock()
	ended := make(chan struct{})
	go func() {
		tests.working.Wait()
		close(ended)
	}()
	if !haveEnded(map[string]chan struct{}{"": ended}, closingLimit) {
		slog.Warn("closing while lists of cases are still written", "limit", closingLimit)
	}
}

// ForgetTests stops the writer of a deleted task and deletes its screenshots.
func ForgetTests(tests *TestService, taskID string) {
	tests.changing.Lock()
	defer tests.changing.Unlock()
	tests.drop(taskID)
	delete(tests.visits, taskID)
	if err := tests.removeScreenshots(taskID); err != nil {
		slog.Error("deleting the screenshots of a task", "task", taskID, "error", err)
	}
}

// Read returns the list of a task, empty without one.
func (tests *TestService) Read(taskID string) (TestList, error) {
	list, err := tests.repository.testList(taskID)
	return list.shown(), err
}

// Progress tells how far the user is with every list.
func (tests *TestService) Progress() ([]TestProgress, error) {
	lists, err := tests.repository.testLists()
	progress := []TestProgress{}
	for _, list := range lists {
		progress = append(progress, list.progress())
	}
	return progress, err
}

// Check records what the user saw of a case; an empty result unticks it. The
// note tells what happens instead.
func (tests *TestService) Check(taskID string, caseID int, result TestResult, note string) error {
	if result != "" && result != TestPassed && result != TestFailed {
		return invalid("a case passes or fails")
	}
	return tests.change(taskID, func(list *TestList) error {
		each, err := list.find(caseID)
		if err != nil {
			return err
		}
		each.Result, each.Before, each.Kept, each.Undecided, each.Told = result, "", false, false, false
		if result == TestFailed {
			each.Note = strings.TrimSpace(note)
		}
		return nil
	})
}

// Add adds a case of the user.
func (tests *TestService) Add(taskID string, action string, expected string) error {
	action, expected, err := wordsOf(action, expected)
	if err != nil {
		return err
	}
	return tests.change(taskID, func(list *TestList) error {
		list.add(action, expected, AuthorUser)
		list.NothingToTest = ""
		return nil
	})
}

// Edit changes the words of a case, which are then those of the user. What
// passed was something else: it is to check.
func (tests *TestService) Edit(taskID string, caseID int, action string, expected string) error {
	action, expected, err := wordsOf(action, expected)
	if err != nil {
		return err
	}
	return tests.change(taskID, func(list *TestList) error {
		each, err := list.find(caseID)
		if err != nil || (each.Action == action && each.Expected == expected) {
			return err
		}
		each.Action, each.Expected, each.Author, each.Told = action, expected, AuthorUser, false
		if each.Result == TestPassed || each.Before == TestPassed {
			each.Result, each.Before, each.Kept, each.Undecided = "", "", false, false
		}
		return nil
	})
}

// Remove takes a case out of the list for good.
func (tests *TestService) Remove(taskID string, caseID int) error {
	return tests.change(taskID, func(list *TestList) error {
		each, err := list.find(caseID)
		if err == nil {
			each.Removed = true
		}
		return err
	})
}

func wordsOf(action string, expected string) (string, string, error) {
	action, expected = strings.TrimSpace(action), strings.TrimSpace(expected)
	if action == "" || expected == "" {
		return "", "", invalid("say what to do and what should happen")
	}
	return action, expected, nil
}

// Write has the list of a task written now: the first time, or again.
func (tests *TestService) Write(taskID string) error {
	placement, placed, err := tests.repository.placementOf(taskID)
	if err != nil {
		return err
	}
	if !placed {
		return conflict("this task is not in the factory")
	}
	current, found, err := locate(tests.repository, placement.TaskID)
	if err != nil {
		return err
	}
	if !found || !current.forUser() {
		return conflict("an agent works on this task: its cases are written when it comes back to you")
	}
	// Trying again shows at once, even when it fails at once too.
	if err := tests.change(taskID, func(list *TestList) error {
		list.State, list.Problem = TestsWriting, ""
		return nil
	}); err != nil {
		return err
	}
	tests.start(current, true, true)
	return nil
}

// LookForChanges has the cases of a task written once its branch has changes,
// for one that had none: the user may have made them, which no turn of an agent
// tells.
func (service *Service) LookForChanges(taskID string) error {
	list, err := service.repository.testList(taskID)
	if err != nil || list.State != TestsUnchanged {
		return err
	}
	service.followTestsAfterTurn(taskID)
	return nil
}

// change edits a list and tells the interface.
func (tests *TestService) change(taskID string, edit func(*TestList) error) error {
	tests.changing.Lock()
	defer tests.changing.Unlock()
	return tests.edit(taskID, edit)
}

// edit is change, for a caller that holds the lock.
func (tests *TestService) edit(taskID string, edit func(*TestList) error) error {
	list, err := tests.repository.testList(taskID)
	if err != nil {
		return err
	}
	if err := edit(&list); err != nil {
		return err
	}
	if err := tests.repository.saveTestList(list); err != nil {
		return err
	}
	if tests.publisher != nil {
		tests.publisher.Publish(domain.EventWorkflowTestsChanged, domain.WorkflowTestsChangedEvent{TaskID: taskID})
	}
	return nil
}

// followTests has the cases of a task written when it comes to the user, and
// stops when it leaves. An agent that still works is waited for.
func (service *Service) followTests(arrived place) {
	tests := service.tests
	if tests == nil {
		return
	}
	if !arrived.forUser() {
		tests.leave(arrived.taskID)
		return
	}
	wanted := arrived.stage.Owner == OwnerHuman && arrived.stage.TestCases
	if service.agents.Busy(arrived.taskID) {
		if wanted {
			tests.postpone(arrived.taskID)
		}
		return
	}
	tests.start(arrived, wanted, false)
}

// followTestsAfterTurn looks at the work again once an agent ended its turn
// while its task is with the user: it may just have handed it over, or have
// changed what the user tests.
func (service *Service) followTestsAfterTurn(taskID string) {
	service.moving.Lock()
	defer service.moving.Unlock()
	current, found, err := service.locate(taskID)
	if err != nil {
		slog.Error("looking for the cases to test of a task", "task", taskID, "error", err)
		return
	}
	if found && current.forUser() {
		service.followTests(current)
	}
}

func (tests *TestService) postpone(taskID string) {
	err := tests.change(taskID, func(list *TestList) error {
		list.State, list.Problem = TestsWaiting, ""
		return nil
	})
	if err != nil {
		slog.Error("putting off the cases to test of a task", "task", taskID, "error", err)
	}
}

// leave stops the writer of a task that is no longer with the user.
func (tests *TestService) leave(taskID string) {
	tests.changing.Lock()
	defer tests.changing.Unlock()
	tests.visits[taskID]++
	tests.drop(taskID)
	list, err := tests.repository.testList(taskID)
	if err == nil && (list.State == TestsWriting || list.State == TestsWaiting) {
		err = tests.edit(taskID, func(list *TestList) error {
			list.State = ""
			return nil
		})
	}
	if err != nil {
		slog.Error("stopping the writer of the cases of a task", "task", taskID, "error", err)
	}
}

func (tests *TestService) drop(taskID string) {
	if run, found := tests.runs[taskID]; found {
		delete(tests.runs, taskID)
		run.cancel()
	}
}

// start looks at the work of a task apart, since reading it takes time, then
// has its cases written when they are wanted.
func (tests *TestService) start(current place, wanted bool, asked bool) {
	tests.changing.Lock()
	defer tests.changing.Unlock()
	visit := tests.visits[current.taskID]
	tests.working.Add(1)
	go func() {
		defer tests.working.Done()
		if err := tests.write(current, visit, wanted, asked); err != nil && !errors.Is(err, context.Canceled) {
			slog.Error("writing the cases to test of a task", "task", current.taskID, "error", err)
		}
	}()
}

func (tests *TestService) write(current place, visit int, wanted bool, asked bool) error {
	taskID := current.taskID
	before, err := tests.repository.testList(taskID)
	if err != nil || (!wanted && len(before.Cases) == 0) {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	change, problem := tests.testers.Change(ctx, taskID, before.writtenFor)
	run := &testRun{cancel: cancel, fingerprint: change.Fingerprint}
	list, started, err := tests.begin(taskID, visit, run, problem, wanted, asked)
	if err != nil || !started {
		return err
	}
	report, err := tests.repository.reportTo(current)
	if err != nil {
		return tests.end(taskID, run, change, WrittenTests{}, err)
	}
	pathOf := func(name string) string { return tests.pathOf(taskID, name) }
	written, err := tests.testers.Write(ctx, TestQuestion{
		TaskID: taskID, Text: testPrompt(change, report, list, pathOf), Screenshots: filepath.Dir(pathOf("any")), Asked: asked,
	})
	return tests.end(taskID, run, change, written, err)
}

// begin has the results checked again when the work changed, and reports
// whether a list is to write.
func (tests *TestService) begin(taskID string, visit int, run *testRun, problem error, wanted bool, asked bool) (TestList, bool, error) {
	tests.changing.Lock()
	defer tests.changing.Unlock()
	if tests.visits[taskID] != visit {
		return TestList{}, false, nil
	}
	list, err := tests.repository.testList(taskID)
	if err != nil {
		return TestList{}, false, err
	}
	unchanged := errors.Is(problem, ErrNothingChanged)
	if !asked && unchanged && list.State == TestsUnchanged {
		return TestList{}, false, nil
	}
	if problem != nil {
		// Nothing tells whether the results still hold.
		run.fingerprint = unknownFingerprint
	}
	known := list.State == TestsWritten && list.fingerprint == run.fingerprint
	if running, found := tests.runs[taskID]; !asked && ((found && running.fingerprint == run.fingerprint) || known) {
		return TestList{}, false, nil
	}
	tests.drop(taskID)
	err = tests.edit(taskID, func(edited *TestList) error {
		edited.outdate(run.fingerprint)
		switch {
		case unchanged && wanted:
			edited.State, edited.Problem = TestsUnchanged, ""
		case problem != nil && wanted:
			edited.fail(problem, tests.now())
		case wanted:
			edited.State, edited.Problem = TestsWriting, ""
		}
		list = *edited
		return nil
	})
	if err != nil || problem != nil || !wanted {
		return list, false, err
	}
	tests.runs[taskID] = run
	return list, true, nil
}

// unknownFingerprint is that of a work that could not be read: no other work
// has it.
const unknownFingerprint = "unknown"

// end keeps what the writer gave, unless the task left or another run took
// over meanwhile.
func (tests *TestService) end(taskID string, run *testRun, change TestedChange, written WrittenTests, problem error) error {
	tests.changing.Lock()
	defer tests.changing.Unlock()
	if tests.runs[taskID] != run {
		return nil
	}
	delete(tests.runs, taskID)
	reply, err := writtenList{}, problem
	if err == nil {
		reply, err = readWrittenList(written.Reply)
	}
	return tests.edit(taskID, func(list *TestList) error {
		if err == nil {
			err = list.take(reply)
		}
		if err != nil {
			list.fail(err, tests.now())
			return nil
		}
		list.State, list.Problem, list.Writer, list.WrittenAt = TestsWritten, "", written.Writer, tests.now()
		list.writtenFor = change.Commit
		return nil
	})
}

func (list *TestList) fail(problem error, at time.Time) {
	list.State, list.Problem, list.FailedAt = TestsFailed, failures.Text(problem), at
}

// withFailures adds to a message of the user the cases that fail, for an agent
// that was not told of them. One asked for changes gets them all.
func (service *Service) withFailures(current place, instruction Instruction) string {
	message, sent := instruction.Message, instruction.StageID != ""
	if !sent {
		message = current.withWayBack(message)
	}
	if service.tests == nil {
		return message
	}
	list, err := service.tests.repository.testList(current.taskID)
	if err != nil {
		slog.Error("reading the cases that fail", "task", current.taskID, "error", err)
		return message
	}
	failing := list.failing(sent)
	if len(failing) == 0 {
		return message
	}
	described := describeFailures(failing, func(name string) string { return service.tests.pathOf(current.taskID, name) })
	if sent || current.forAgent() {
		return message + "\n\nThe user tested the work, and these cases fail. Find the cause of each and fix it:\n\n" + described
	}
	return message + "\n\nFor your information, the user is testing the work and found cases that fail. " +
		"They send them back themselves once they are done: fix them now only if the message asks for it.\n\n" + described
}

// toldFailures notes that the agent knows of the cases that fail.
func (service *Service) toldFailures(taskID string) error {
	if service.tests == nil {
		return nil
	}
	service.tests.changing.Lock()
	defer service.tests.changing.Unlock()
	list, err := service.tests.repository.testList(taskID)
	if err != nil || len(list.failing(false)) == 0 {
		return err
	}
	return service.tests.edit(taskID, func(list *TestList) error {
		for index := range list.Cases {
			each := &list.Cases[index]
			each.Told = each.Told || each.Result == TestFailed
		}
		return nil
	})
}
