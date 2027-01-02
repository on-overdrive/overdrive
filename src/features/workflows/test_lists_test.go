package workflows

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// scriptedTester writes what the test says, and keeps what it was asked.
type scriptedTester struct {
	change  TestedChange
	problem error
	asked   chan string
	replies chan string
}

func (tester *scriptedTester) Change(_ context.Context, _ string, since string) (TestedChange, error) {
	change := tester.change
	if since == "" {
		change.Since = ""
	}
	return change, tester.problem
}

func (tester *scriptedTester) Write(ctx context.Context, question TestQuestion) (WrittenTests, error) {
	select {
	case tester.asked <- question.Text:
	case <-ctx.Done():
		return WrittenTests{}, ctx.Err()
	}
	select {
	case reply := <-tester.replies:
		if reply == "" {
			return WrittenTests{}, errors.New("no answer")
		}
		return WrittenTests{Writer: "codex", Reply: reply}, nil
	case <-ctx.Done():
		return WrittenTests{}, ctx.Err()
	}
}

const twoCases = `Here it is: {"cases": [
	{"action": "Apply WELCOME10 to a cart of 50", "expected": "The total shows 45"},
	{"action": "Remove the last item", "expected": "The discount goes away"}]}`

// tested is returned with a list of cases to write in “Review”.
func tested(t *testing.T) (*Service, *TestService, *scriptedTester, *toldAgents) {
	t.Helper()
	service, agents := returned(t)
	changed(t, service, func(stages map[string]*Stage) { stages["review"].TestCases = true })
	tester := &scriptedTester{
		change: TestedChange{Title: "Discounts", Request: "Add discount codes", Diff: "+code", Since: "+since", Commit: "one", Fingerprint: "one"},
		asked:  make(chan string, 1), replies: make(chan string, 1),
	}
	tests := NewTestService(service.repository, tester, nil, t.TempDir())
	must(t, UseTests(service, tests))
	return service, tests, tester, agents
}

func handOverTo(t *testing.T, service *Service, stage string) {
	t.Helper()
	_, err := Move(service, "task", stage, "Added the codes", false)
	must(t, err)
}

// answered gives a reply to the writer, and returns the list and the question.
func answered(t *testing.T, tests *TestService, tester *scriptedTester, reply string) (TestList, string) {
	t.Helper()
	question := ""
	select {
	case question = <-tester.asked:
	case <-time.After(5 * time.Second):
		t.Fatal("nobody asked for the cases")
	}
	tester.replies <- reply
	return settled(t, tests), question
}

// settled waits for the runs to end.
func settled(t *testing.T, tests *TestService) TestList {
	t.Helper()
	tests.working.Wait()
	list, err := tests.Read("task")
	must(t, err)
	return list
}

func change(tester *scriptedTester, version string) {
	tester.change.Fingerprint, tester.change.Commit = version, version
}

func resultsOf(list TestList) string {
	results := []string{}
	for _, each := range list.Cases {
		result := string(each.Result)
		if each.Before != "" {
			result = "again, " + string(each.Before)
		}
		if each.Kept {
			result += " before"
		}
		results = append(results, result)
	}
	return strings.Join(results, "|")
}

func TestAnotherAgentWritesTheCasesOnArrival(t *testing.T) {
	service, tests, tester, _ := tested(t)
	handOverTo(t, service, "Review")
	list, question := answered(t, tests, tester, twoCases)
	if list.State != TestsWritten || list.Writer != "codex" || len(list.Cases) != 2 || list.Cases[1].Expected != "The discount goes away" || list.Cases[0].Author != AuthorAgent {
		t.Fatalf("list = %+v", list)
	}
	for _, expected := range []string{"Add discount codes", "+code", "Discounts"} {
		if !strings.Contains(question, expected) {
			t.Errorf("the question lacks %q", expected)
		}
	}
	if resultsOf(list) != "|" {
		t.Errorf("results = %q, want nothing ticked", resultsOf(list))
	}
}

func TestNoListWithoutTheSwitch(t *testing.T) {
	service, tests, tester, _ := tested(t)
	changed(t, service, func(stages map[string]*Stage) { stages["review"].TestCases = false })
	handOverTo(t, service, "Review")
	if list := settled(t, tests); list.State != "" || len(tester.asked) != 0 {
		t.Fatalf("list = %+v", list)
	}
}

func TestTheWriterTellsThatNothingIsToTry(t *testing.T) {
	service, tests, tester, _ := tested(t)
	handOverTo(t, service, "Review")
	list, _ := answered(t, tests, tester, `{"nothing_to_test": "Only renames a package", "cases": []}`)
	if list.State != TestsWritten || list.NothingToTest != "Only renames a package" || len(list.Cases) != 0 {
		t.Fatalf("list = %+v", list)
	}
}

func TestAReplyThatCannotBeReadIsAFailureToTryAgain(t *testing.T) {
	for _, reply := range []string{"", "I cannot", `{"cases": []}`, `{"cases": [{"action": "", "expected": "x"}]}`} {
		service, tests, tester, _ := tested(t)
		handOverTo(t, service, "Review")
		if list, _ := answered(t, tests, tester, reply); list.State != TestsFailed || list.Problem == "" {
			t.Fatalf("%q: list = %+v", reply, list)
		}
		must(t, tests.Write("task"))
		if list, _ := answered(t, tests, tester, twoCases); list.State != TestsWritten || list.Problem != "" || len(list.Cases) != 2 {
			t.Fatalf("%q: list = %+v", reply, list)
		}
	}
}

func TestWorkThatComesBackHasItsAffectedCasesCheckedAgain(t *testing.T) {
	service, tests, tester, _ := tested(t)
	handOverTo(t, service, "Review")
	answered(t, tests, tester, twoCases)
	must(t, tests.Add("task", "Pay by card", "The receipt shows 45"))
	must(t, tests.Check("task", 1, TestPassed, ""))
	must(t, tests.Check("task", 2, TestFailed, "It stays"))
	must(t, tests.Check("task", 3, TestPassed, ""))
	must(t, tests.AddScreenshot("task", 2, TestScreenshot{Data: "aGk=", MediaType: "image/png"}))
	shown, _ := tests.Read("task")

	handOverTo(t, service, "Build")
	change(tester, "two")
	handOverTo(t, service, "Review")
	list, question := answered(t, tests, tester, `{"retest": [3], "cases": [{"action": "Apply an expired code", "expected": "A message"}]}`)
	if resultsOf(list) != "passed before|again, failed|again, passed|" {
		t.Fatalf("results = %q", resultsOf(list))
	}
	if list.Cases[1].Note != "It stays" || list.Cases[2].Author != AuthorUser {
		t.Errorf("cases = %+v", list.Cases)
	}
	for _, expected := range []string{"+since", "It stays", "Pay by card", tests.pathOf("task", shown.Cases[1].Screenshots[0])} {
		if !strings.Contains(question, expected) {
			t.Errorf("the question lacks %q", expected)
		}
	}

	// The third case is still to check: a later round that leaves it alone
	// does not tick it.
	handOverTo(t, service, "Build")
	change(tester, "three")
	handOverTo(t, service, "Review")
	if list, _ = answered(t, tests, tester, `{"retest": [], "cases": []}`); resultsOf(list) != "passed before|again, failed|again, passed|" {
		t.Fatalf("results = %q", resultsOf(list))
	}
}

func TestEveryCaseIsToCheckAgainWithoutAWordOfTheWriter(t *testing.T) {
	for name, reply := range map[string]string{"failed": "", "silent": `{"cases": [{"action": "New", "expected": "Works"}]}`} {
		service, tests, tester, _ := tested(t)
		handOverTo(t, service, "Review")
		answered(t, tests, tester, twoCases)
		must(t, tests.Check("task", 1, TestPassed, ""))
		handOverTo(t, service, "Build")
		change(tester, "two")
		handOverTo(t, service, "Review")
		if list, _ := answered(t, tests, tester, reply); list.Cases[0].Before != TestPassed || list.Cases[0].Result != "" {
			t.Errorf("%s: cases = %+v", name, list.Cases)
		}
	}
}

func TestWorkThatDidNotChangeKeepsItsListAsItIs(t *testing.T) {
	service, tests, tester, _ := tested(t)
	handOverTo(t, service, "Review")
	answered(t, tests, tester, twoCases)
	must(t, tests.Check("task", 1, TestPassed, ""))
	handOverTo(t, service, "Build")
	handOverTo(t, service, "Review")
	if list := settled(t, tests); resultsOf(list) != "passed|" || len(tester.asked) != 0 {
		t.Fatalf("results = %q, asked %d", resultsOf(list), len(tester.asked))
	}
}

func TestTheUserHasTheLastWordOnTheCases(t *testing.T) {
	service, tests, tester, _ := tested(t)
	handOverTo(t, service, "Review")
	answered(t, tests, tester, twoCases)
	must(t, tests.Edit("task", 1, "Apply SUMMER", "The total shows 40"))
	must(t, tests.Remove("task", 2))
	handOverTo(t, service, "Build")
	change(tester, "two")
	handOverTo(t, service, "Review")
	list, question := answered(t, tests, tester, `{"retest": [], "changed": [{"id": 1, "action": "Mine", "expected": "Mine"}],
		"cases": [{"action": "remove the last item ", "expected": "The discount goes away"}, {"action": "Apply SUMMER", "expected": "The total shows 40"}]}`)
	if len(list.Cases) != 1 || list.Cases[0].Action != "Apply SUMMER" || list.Cases[0].Author != AuthorUser {
		t.Fatalf("cases = %+v", list.Cases)
	}
	if !strings.Contains(question, "Remove the last item") {
		t.Error("the writer is not told of the case the user removed")
	}
	for name, err := range map[string]error{
		"no action": tests.Add("task", " ", "x"), "no expected": tests.Edit("task", 1, "x", ""),
		"removed": tests.Check("task", 2, TestPassed, ""), "unknown result": tests.Check("task", 1, "maybe", ""),
	} {
		if err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestTheWriterCorrectsItsOwnCases(t *testing.T) {
	service, tests, tester, _ := tested(t)
	handOverTo(t, service, "Review")
	answered(t, tests, tester, twoCases)
	must(t, tests.Check("task", 1, TestPassed, ""))
	handOverTo(t, service, "Build")
	change(tester, "two")
	handOverTo(t, service, "Review")
	list, _ := answered(t, tests, tester, `{"retest": [], "changed": [{"id": 1, "action": "Apply WELCOME20", "expected": "The total shows 40"}]}`)
	if list.Cases[0].Action != "Apply WELCOME20" || resultsOf(list) != "again, passed|" {
		t.Fatalf("cases = %+v", list.Cases)
	}
}

func TestACaseTickedWhileTheListIsWrittenStaysTicked(t *testing.T) {
	service, tests, tester, _ := tested(t)
	handOverTo(t, service, "Review")
	answered(t, tests, tester, twoCases)
	must(t, tests.Check("task", 1, TestPassed, ""))
	handOverTo(t, service, "Build")
	change(tester, "two")
	handOverTo(t, service, "Review")
	<-tester.asked
	must(t, tests.Check("task", 1, TestPassed, ""))
	tester.replies <- `{"retest": [1], "cases": []}`
	if list := settled(t, tests); resultsOf(list) != "passed|" {
		t.Fatalf("results = %q", resultsOf(list))
	}
}

func TestTheFailingCasesGoBackWithTheWork(t *testing.T) {
	service, tests, tester, agents := tested(t)
	handOverTo(t, service, "Review")
	answered(t, tests, tester, twoCases)
	must(t, tests.Check("task", 1, TestPassed, ""))
	must(t, tests.Check("task", 2, TestFailed, "It stays at -5"))
	image := TestScreenshot{Data: base64.StdEncoding.EncodeToString([]byte("pixels")), MediaType: "image/png"}
	must(t, tests.AddScreenshot("task", 2, image))

	must(t, service.Instruct(Instruction{TaskID: "task", Message: "Where is the cart?"}))
	if message := agents.told[len(agents.told)-1].Message; !strings.Contains(message, "It stays at -5") || !strings.Contains(message, "only if the message asks for it") {
		t.Fatalf("message = %q", message)
	}
	must(t, service.Instruct(Instruction{TaskID: "task", Message: "Fix it", StageID: "build"}))
	message := agents.told[len(agents.told)-1].Message
	if stageOf(t, service) != "Build" || !strings.HasPrefix(message, "Fix it") || !strings.Contains(message, "Remove the last item") || strings.Contains(message, "WELCOME10") {
		t.Fatalf("message = %q", message)
	}
	list, _ := tests.Read("task")
	path := tests.pathOf("task", list.Cases[1].Screenshots[0])
	if content, err := os.ReadFile(path); err != nil || string(content) != "pixels" || !strings.Contains(message, path) {
		t.Fatalf("the agent cannot find the screenshot %q in %q: %v", path, message, err)
	}
	must(t, service.Instruct(Instruction{TaskID: "task", Message: "Rename it too"}))
	if message := agents.told[len(agents.told)-1].Message; message != "Rename it too" {
		t.Fatalf("message = %q, want the cases told once", message)
	}
}

func TestAMessageThatDoesNotArriveLeavesTheCasesToTell(t *testing.T) {
	service, tests, tester, agents := tested(t)
	handOverTo(t, service, "Review")
	answered(t, tests, tester, twoCases)
	must(t, tests.Check("task", 1, TestFailed, "Still 50"))
	agents.refused = errors.New("refused")
	if err := service.Instruct(Instruction{TaskID: "task", Message: "Hello"}); err == nil {
		t.Fatal("no error")
	}
	agents.refused = nil
	must(t, service.Instruct(Instruction{TaskID: "task", Message: "Hello"}))
	if message := agents.told[len(agents.told)-1].Message; !strings.Contains(message, "Still 50") {
		t.Fatalf("message = %q", message)
	}
}

func TestScreenshotsAreShownAndRemoved(t *testing.T) {
	service, tests, tester, _ := tested(t)
	handOverTo(t, service, "Review")
	answered(t, tests, tester, twoCases)
	if err := tests.AddScreenshot("task", 1, TestScreenshot{Data: "aGk=", MediaType: "text/html"}); err == nil {
		t.Error("kept a file that is not an image")
	}
	must(t, tests.AddScreenshot("task", 1, TestScreenshot{Data: "aGk=", MediaType: "image/jpeg"}))
	list, _ := tests.Read("task")
	name := list.Cases[0].Screenshots[0]
	if shown, err := tests.Screenshot("task", name); err != nil || shown != "data:image/jpeg;base64,aGk=" {
		t.Fatalf("shown = %q, %v", shown, err)
	}
	if _, err := tests.Screenshot("task", "../../secret.png"); err == nil {
		t.Error("read a file outside the list")
	}
	must(t, tests.RemoveScreenshot("task", 1, name))
	if _, err := os.Stat(tests.pathOf("task", name)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the file stays: %v", err)
	}
}

func TestAWriterWaitsForTheEndOfTheTurn(t *testing.T) {
	service, tests, tester, agents := tested(t)
	agents.busy = true
	handOverTo(t, service, "Review")
	if list := settled(t, tests); list.State != TestsWaiting || len(tester.asked) != 0 {
		t.Fatalf("list = %+v", list)
	}
	endTurn(service, agents)
	if list, _ := answered(t, tests, tester, twoCases); list.State != TestsWritten {
		t.Fatalf("list = %+v", list)
	}
	// The agent answers a question and changes nothing, then changes the work.
	must(t, tests.Check("task", 1, TestPassed, ""))
	endTurn(service, agents)
	if list := settled(t, tests); resultsOf(list) != "passed|" {
		t.Fatalf("results = %q", resultsOf(list))
	}
	change(tester, "two")
	endTurn(service, agents)
	if list, _ := answered(t, tests, tester, `{"retest": [1]}`); resultsOf(list) != "again, passed|" {
		t.Fatalf("results = %q", resultsOf(list))
	}
}

func TestATaskThatLeavesStopsTheWriter(t *testing.T) {
	service, tests, tester, _ := tested(t)
	handOverTo(t, service, "Review")
	<-tester.asked
	handOverTo(t, service, "Build")
	if list := settled(t, tests); list.State != "" || len(list.Cases) != 0 {
		t.Fatalf("list = %+v", list)
	}
}

func TestAListOutlivesOverdriveAndGoesWithItsTask(t *testing.T) {
	service, tests, tester, _ := tested(t)
	handOverTo(t, service, "Review")
	answered(t, tests, tester, twoCases)
	must(t, tests.Check("task", 1, TestFailed, "No"))
	must(t, tests.AddScreenshot("task", 1, TestScreenshot{Data: "aGk=", MediaType: "image/png"}))
	must(t, tests.Write("task"))
	<-tester.asked

	again := NewTestService(service.repository, tester, nil, tests.directory)
	must(t, UseTests(service, again))
	list, err := again.Read("task")
	if err != nil || list.State != TestsInterrupted || resultsOf(list) != "failed|" {
		t.Fatalf("list = %+v, %v", list, err)
	}
	progress, err := again.Progress()
	if err != nil || len(progress) != 1 || progress[0] != (TestProgress{TaskID: "task", State: TestsInterrupted, Total: 2, Failed: 1}) {
		t.Fatalf("progress = %+v, %v", progress, err)
	}
	StopTests(service)
	path := again.pathOf("task", list.Cases[0].Screenshots[0])
	deleteTask(t, service.repository.database)
	ForgetTests(again, "task")
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the screenshot outlives its task: %v", err)
	}
	if progress, _ := again.Progress(); len(progress) != 0 {
		t.Errorf("progress = %+v", progress)
	}
}

func deleteTask(t *testing.T, connection *sql.DB) {
	t.Helper()
	_, err := connection.Exec(`DELETE FROM tasks WHERE id = 'task'`)
	must(t, err)
}

func TestOnlyAStageOfTheUserWithTheSwitchNeedsTheNewestFormat(t *testing.T) {
	workflow := sample()
	workflow.Stages[0].LatestBase, workflow.Stages[0].Checks = true, true
	if format := workflow.blueprintFormat(); format != basedBlueprintFormat {
		t.Errorf("format = %d without the switch", format)
	}
	workflow.Stages[1].TestCases = true
	content, err := encodeBlueprint(workflow)
	must(t, err)
	read, err := decodeBlueprint(content)
	if err != nil || !read.Stages[1].TestCases || !strings.Contains(string(content), `"overdriveWorkflow": 4`) {
		t.Fatalf("read = %+v, %v", read, err)
	}
}

func TestABranchWithoutAChangeIsNoFailure(t *testing.T) {
	service, tests, tester, _ := tested(t)
	tester.problem = fmt.Errorf("reading the work: %w", ErrNothingChanged)
	handOverTo(t, service, "Review")
	if list := settled(t, tests); list.State != TestsUnchanged || list.Problem != "" {
		t.Fatalf("list = %+v", list)
	}
	// Still none: nothing is asked, and the list stays as it is.
	must(t, service.LookForChanges("task"))
	if list := settled(t, tests); list.State != TestsUnchanged {
		t.Fatalf("list = %+v", list)
	}
	// Once there is one, whoever made it, the cases are written as on arrival.
	tester.problem = nil
	must(t, service.LookForChanges("task"))
	if list, _ := answered(t, tests, tester, twoCases); list.State != TestsWritten || len(list.Cases) != 2 {
		t.Fatalf("list = %+v", list)
	}
	// A list that is written is left alone.
	change(tester, "two")
	must(t, service.LookForChanges("task"))
	if list := settled(t, tests); list.State != TestsWritten {
		t.Fatalf("list = %+v", list)
	}
}

func TestTheChangesOfAnAgentAreNoticedAtTheEndOfItsTurn(t *testing.T) {
	service, tests, tester, _ := tested(t)
	tester.problem = ErrNothingChanged
	handOverTo(t, service, "Review")
	settled(t, tests)
	tester.problem = nil
	service.followTestsAfterTurn("task")
	if list, _ := answered(t, tests, tester, twoCases); len(list.Cases) != 2 {
		t.Fatalf("list = %+v", list)
	}
}

func TestAFailureReadsWellAndTellsWhenItHappenedAgain(t *testing.T) {
	service, tests, tester, _ := tested(t)
	tester.problem = fmt.Errorf("reading the work: %w", failures.New(failures.KindGitFailed, "git is not there"))
	at := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	tests.now = func() time.Time { return at }
	handOverTo(t, service, "Review")
	if list := settled(t, tests); list.State != TestsFailed || list.Problem != "reading the work: git is not there" || !list.FailedAt.Equal(at) {
		t.Fatalf("list = %+v", list)
	}
	at = at.Add(time.Minute)
	must(t, tests.Write("task"))
	if list := settled(t, tests); list.State != TestsFailed || !list.FailedAt.Equal(at) {
		t.Fatalf("list = %+v, want it to fail again at %v", list, at)
	}
}

// Trying again shows at once, whatever it takes to fail.
func TestTryingAgainShowsAtOnce(t *testing.T) {
	service, tests, tester, _ := tested(t)
	tester.problem = errors.New("not there")
	handOverTo(t, service, "Review")
	settled(t, tests)
	tests.testers = slowTester{tester, make(chan struct{})}
	must(t, tests.Write("task"))
	if list, err := tests.Read("task"); err != nil || list.State != TestsWriting || list.Problem != "" {
		t.Fatalf("list = %+v, %v", list, err)
	}
	close(tests.testers.(slowTester).held)
	if list := settled(t, tests); list.State != TestsFailed {
		t.Fatalf("list = %+v", list)
	}
}

// slowTester reads the work once it is let to.
type slowTester struct {
	*scriptedTester
	held chan struct{}
}

func (tester slowTester) Change(ctx context.Context, taskID string, since string) (TestedChange, error) {
	<-tester.held
	return tester.scriptedTester.Change(ctx, taskID, since)
}
