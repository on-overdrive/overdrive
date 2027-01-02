package workflows

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// TestResult is what the user saw of a case.
type TestResult string

// Test results; empty for a case to check.
const (
	TestPassed TestResult = "passed"
	TestFailed TestResult = "failed"
)

// TestAuthor tells whose words a case is in.
type TestAuthor string

// Test authors.
const (
	AuthorAgent TestAuthor = "agent"
	AuthorUser  TestAuthor = "user"
)

// TestListState tells where the writing of a list is.
type TestListState string

// States of a list; empty when nobody asked for one, or the task left first.
const (
	// TestsWaiting waits for the agent at work to end its turn.
	TestsWaiting TestListState = "waiting"
	TestsWriting TestListState = "writing"
	TestsWritten TestListState = "written"
	TestsFailed  TestListState = "failed"
	// TestsInterrupted tells that Overdrive closed before the list was written.
	TestsInterrupted TestListState = "interrupted"
	// TestsUnchanged tells that the branch has no change to test yet.
	TestsUnchanged TestListState = "unchanged"
)

// TestCase is something for the user to try, and what they saw.
type TestCase struct {
	// ID is its number in the list, never given again.
	ID       int        `json:"id"`
	Action   string     `json:"action"`
	Expected string     `json:"expected"`
	Author   TestAuthor `json:"author"`
	Result   TestResult `json:"result"`
	// Before is the result it had before the work changed: it is to check again.
	Before TestResult `json:"before"`
	// Kept tells that it was checked before the last changes, which leave it
	// alone according to the writer.
	Kept bool `json:"kept"`
	// Note is what happens instead, for a case that fails or did.
	Note string `json:"note"`
	// Screenshots are names for TestService.Screenshot.
	Screenshots []string `json:"screenshots"`
	// Undecided waits for the writer to tell whether the changes affect it.
	Undecided bool `json:"undecided,omitempty"`
	// Removed keeps the writer from giving it again.
	Removed bool `json:"removed,omitempty"`
	// Told tells that the agent knows that it fails.
	Told bool `json:"told,omitempty"`
}

// TestList is what the user tests of a task.
type TestList struct {
	TaskID string        `json:"taskId"`
	State  TestListState `json:"state"`
	// Writer is the agent that wrote it; empty before.
	Writer    string    `json:"writer"`
	WrittenAt time.Time `json:"writtenAt"`
	// NothingToTest is why the writer gave no case.
	NothingToTest string `json:"nothingToTest"`
	// Problem is why the list could not be written.
	Problem string `json:"problem"`
	// FailedAt is when it could not.
	FailedAt time.Time  `json:"failedAt"`
	Cases    []TestCase `json:"cases"`
	// writtenFor is the commit the last list was written for.
	writtenFor string
	// fingerprint is that of the work the results are about.
	fingerprint string
}

// TestProgress is how far the user is, for the graph.
type TestProgress struct {
	TaskID string        `json:"taskId"`
	State  TestListState `json:"state"`
	Total  int           `json:"total"`
	Passed int           `json:"passed"`
	Failed int           `json:"failed"`
}

func (list TestList) progress() TestProgress {
	progress := TestProgress{TaskID: list.TaskID, State: list.State}
	for _, each := range list.Cases {
		if each.Removed {
			continue
		}
		progress.Total++
		switch each.Result {
		case TestPassed:
			progress.Passed++
		case TestFailed:
			progress.Failed++
		}
	}
	return progress
}

// shown is the list without the cases the user removed.
func (list TestList) shown() TestList {
	list.Cases = slices.DeleteFunc(slices.Clone(list.Cases), func(each TestCase) bool { return each.Removed })
	return list
}

// find returns a case that was not removed.
func (list *TestList) find(caseID int) (*TestCase, error) {
	for index := range list.Cases {
		if each := &list.Cases[index]; each.ID == caseID && !each.Removed {
			return each, nil
		}
	}
	return nil, invalid("this case is no longer in the list")
}

// add gives a case the number after the last one ever given.
func (list *TestList) add(action string, expected string, author TestAuthor) {
	number := 1
	if count := len(list.Cases); count > 0 {
		number = list.Cases[count-1].ID + 1
	}
	list.Cases = append(list.Cases, TestCase{ID: number, Action: action, Expected: expected, Author: author, Screenshots: []string{}})
}

func (list TestList) holds(action string, expected string) bool {
	return slices.ContainsFunc(list.Cases, func(each TestCase) bool {
		return sameWords(each.Action, action) && sameWords(each.Expected, expected)
	})
}

func sameWords(first string, second string) bool {
	return strings.EqualFold(strings.Join(strings.Fields(first), " "), strings.Join(strings.Fields(second), " "))
}

// outdate has every result checked again when the work is no longer the one
// they are about. Those that passed wait for the word of the writer.
func (list *TestList) outdate(fingerprint string) {
	known := list.fingerprint
	list.fingerprint = fingerprint
	if known == "" || known == fingerprint {
		return
	}
	for index := range list.Cases {
		each := &list.Cases[index]
		if each.Result == "" {
			continue
		}
		if each.Result == TestPassed {
			each.Undecided = true
			each.Note = ""
		}
		each.Before, each.Result, each.Kept, each.Told = each.Result, "", false, false
	}
}

// take adds what the writer gave. It never ticks a case, but the ones that
// passed before changes it says leave them alone.
func (list *TestList) take(written writtenList) error {
	if len(written.Cases) == 0 && strings.TrimSpace(written.NothingToTest) == "" && len(list.shown().Cases) == 0 {
		return invalid("the agent gave no case, and did not say why")
	}
	for _, correction := range written.Changed {
		list.correct(correction)
	}
	for index := range list.Cases {
		each := &list.Cases[index]
		// Without its word on the cases, all are to check again.
		if each.Undecided && written.Retest != nil && !slices.Contains(*written.Retest, each.ID) {
			each.Result, each.Before, each.Kept = TestPassed, "", true
		}
		each.Undecided = false
	}
	for _, added := range written.Cases {
		if !list.holds(added.Action, added.Expected) {
			list.add(added.Action, added.Expected, AuthorAgent)
		}
	}
	list.NothingToTest = ""
	if len(list.shown().Cases) == 0 {
		list.NothingToTest = strings.TrimSpace(written.NothingToTest)
	}
	return nil
}

// correct changes the words of a case of an agent, which is then to check.
func (list *TestList) correct(correction writtenCase) {
	each, err := list.find(correction.ID)
	if err != nil || each.Author != AuthorAgent || (sameWords(each.Action, correction.Action) && sameWords(each.Expected, correction.Expected)) {
		return
	}
	each.Action, each.Expected, each.Undecided = correction.Action, correction.Expected, false
	if each.Result != "" {
		each.Before, each.Result, each.Kept = each.Result, "", false
	}
}

// failing returns the cases that fail: all of them, or those the agent was not
// told of.
func (list TestList) failing(all bool) []TestCase {
	failing := []TestCase{}
	for _, each := range list.Cases {
		if !each.Removed && each.Result == TestFailed && (all || !each.Told) {
			failing = append(failing, each)
		}
	}
	return failing
}

// describeFailures tells an agent what the user saw, with where the
// screenshots are.
func describeFailures(failing []TestCase, pathOf func(string) string) string {
	described := []string{}
	for _, each := range failing {
		lines := []string{fmt.Sprintf("%d. What the user did: %s", each.ID, each.Action), "   What should happen: " + each.Expected}
		if each.Note != "" {
			lines = append(lines, "   What happens: "+strings.ReplaceAll(each.Note, "\n", "\n   "))
		}
		for _, name := range each.Screenshots {
			lines = append(lines, "   Screenshot, an image to open: "+pathOf(name))
		}
		described = append(described, strings.Join(lines, "\n"))
	}
	return strings.Join(described, "\n")
}
