package automerge

import (
	"sync"
	"testing"

	"github.com/overdrive-app/overdrive/src/shared/eventbus"
)

func TestBlockersOf(t *testing.T) {
	rules := defaultRules()
	rules.MinimumApprovals = 2
	ready := PullRequest{Number: 7, State: PullRequestOpen, Checks: ChecksPassing, Approvals: 2}

	cases := []struct {
		name  string
		rules Rules
		pull  PullRequest
		want  []string
	}{
		{"ready", rules, ready, []string{}},
		{"no pull request", rules, PullRequest{}, []string{BlockerNoPullRequest}},
		{"draft", rules, with(ready, func(pull *PullRequest) { pull.State = PullRequestDraft }), []string{BlockerDraft}},
		{"conflicts", rules, with(ready, func(pull *PullRequest) { pull.HasConflicts = true }), []string{BlockerConflicts}},
		{"one approval short", rules, with(ready, func(pull *PullRequest) { pull.Approvals = 1 }), []string{BlockerApprovals}},
		{"no approval needed", with(rules, func(rules *Rules) { rules.MinimumApprovals = 0 }),
			with(ready, func(pull *PullRequest) { pull.Approvals = 0 }), []string{}},
		{"changes requested", rules, with(ready, func(pull *PullRequest) { pull.ChangesRequested = 1 }), []string{BlockerChangesRequested}},
		{"changes requested allowed", with(rules, func(rules *Rules) { rules.BlockOnChangesRequested = false }),
			with(ready, func(pull *PullRequest) { pull.ChangesRequested = 1 }), []string{}},
		{"checks running", rules, with(ready, func(pull *PullRequest) { pull.Checks = ChecksPending }), []string{BlockerChecksPending}},
		{"checks failing", rules, with(ready, func(pull *PullRequest) { pull.Checks = ChecksFailing }), []string{BlockerChecksFailing}},
		{"checks ignored", with(rules, func(rules *Rules) { rules.RequirePassingChecks = false }),
			with(ready, func(pull *PullRequest) { pull.Checks = ChecksFailing }), []string{}},
		{"no checks allowed", rules, with(ready, func(pull *PullRequest) { pull.Checks = ChecksNone }), []string{}},
		{"no checks refused", with(rules, func(rules *Rules) { rules.AllowWithoutChecks = false }),
			with(ready, func(pull *PullRequest) { pull.Checks = ChecksNone }), []string{BlockerNoChecks}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			codes := []string{}
			for _, blocker := range blockersOf(testCase.rules, testCase.pull) {
				codes = append(codes, blocker.Code)
			}
			if len(codes) != len(testCase.want) {
				t.Fatalf("blockers = %v, want %v", codes, testCase.want)
			}
			for index := range codes {
				if codes[index] != testCase.want[index] {
					t.Fatalf("blockers = %v, want %v", codes, testCase.want)
				}
			}
		})
	}
}

func with[Value any](value Value, change func(*Value)) Value {
	change(&value)
	return value
}

type memorySettings struct {
	mutex  sync.Mutex
	values map[string]string
}

func (settings *memorySettings) Get(key string) (string, bool, error) {
	settings.mutex.Lock()
	defer settings.mutex.Unlock()
	value, found := settings.values[key]
	return value, found, nil
}

func (settings *memorySettings) Set(key string, value string) error {
	settings.mutex.Lock()
	defer settings.mutex.Unlock()
	settings.values[key] = value
	return nil
}

type oneTask struct{}

func (oneTask) Task(taskID string) (Task, bool, error) {
	return Task{ID: taskID, Title: "Login", WorktreePath: "/worktree", Branch: "login"}, taskID == "task", nil
}

type fakeForge struct {
	pull   PullRequest
	merged []MergeRequest
}

func (forge *fakeForge) PullRequest(string, string, string) (PullRequest, error) {
	return forge.pull, nil
}
func (forge *fakeForge) Merge(request MergeRequest) error {
	forge.merged = append(forge.merged, request)
	forge.pull.State = PullRequestMerged
	return nil
}

func TestMergesOnceTheRulesAreMet(t *testing.T) {
	forge := &fakeForge{pull: PullRequest{Number: 7, State: PullRequestOpen, HeadSHA: "abc", Checks: ChecksPending, Approvals: 1}}
	service := NewService(oneTask{}, forge, &memorySettings{values: map[string]string{}}, eventbus.New())
	service.mutex.Lock()
	service.watches["task"] = &Status{TaskID: "task", State: StateWaiting}
	service.mutex.Unlock()

	service.check("task")
	if len(forge.merged) != 0 || service.Statuses()[0].Blockers[0].Code != BlockerChecksPending {
		t.Fatalf("merged %v with checks running, status %+v", forge.merged, service.Statuses())
	}

	forge.pull.Checks = ChecksPassing
	service.check("task")
	if len(forge.merged) != 1 || forge.merged[0].HeadSHA != "abc" || forge.merged[0].Method != defaultMethod || !forge.merged[0].DeleteBranch {
		t.Fatalf("merged = %+v", forge.merged)
	}
	if state := service.Statuses()[0].State; state != StateMerged {
		t.Fatalf("state = %s, want merged", state)
	}
	if ids := service.waitingTaskIDs(); len(ids) != 0 {
		t.Fatalf("a merged task is still checked: %v", ids)
	}
}

func TestRulesStayWithinBounds(t *testing.T) {
	service := NewService(oneTask{}, &fakeForge{}, &memorySettings{values: map[string]string{}}, eventbus.New())
	rules, err := service.SetRules(Rules{MinimumApprovals: 50, Method: "force"})
	if err != nil {
		t.Fatal(err)
	}
	if rules.MinimumApprovals != maximumApprovals || rules.Method != defaultMethod || service.Rules() != rules {
		t.Fatalf("rules = %+v", rules)
	}
}
