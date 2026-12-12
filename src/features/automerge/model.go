// Package automerge merges the pull request of a task once it meets the
// rules the user chose: enough approvals, no change requested, passing
// checks and no conflict. It works with GitHub, GitLab and Gitea.
package automerge

import "time"

const (
	defaultMinimumApprovals = 1
	maximumApprovals        = 10
	defaultMethod           = "squash"
)

// Ways to merge a pull request.
var methods = []string{"merge", "squash", "rebase"}

// Rules tell when a pull request merges, and how.
type Rules struct {
	// MinimumApprovals counts the reviewers whose approval covers the
	// latest commit.
	MinimumApprovals int `json:"minimumApprovals"`
	// RequirePassingChecks waits for every check of the latest commit to
	// pass.
	RequirePassingChecks bool `json:"requirePassingChecks"`
	// AllowWithoutChecks merges a pull request that has no check at all.
	AllowWithoutChecks bool `json:"allowWithoutChecks"`
	// BlockOnChangesRequested waits while a reviewer asks for changes.
	BlockOnChangesRequested bool `json:"blockOnChangesRequested"`
	// Method is merge, squash or rebase.
	Method       string `json:"method"`
	DeleteBranch bool   `json:"deleteBranch"`
}

// defaultRules are the rules before the user changes them.
func defaultRules() Rules {
	return Rules{
		MinimumApprovals:        defaultMinimumApprovals,
		RequirePassingChecks:    true,
		AllowWithoutChecks:      true,
		BlockOnChangesRequested: true,
		Method:                  defaultMethod,
		DeleteBranch:            true,
	}
}

// States of the automatic merge of a task.
const (
	StateWaiting = "waiting"
	StateMerged  = "merged"
	StateClosed  = "closed"
	StateFailed  = "failed"
)

// Codes of what holds a merge back.
const (
	BlockerNoPullRequest    = "noPullRequest"
	BlockerDraft            = "draft"
	BlockerConflicts        = "conflicts"
	BlockerApprovals        = "approvals"
	BlockerChangesRequested = "changesRequested"
	BlockerChecksFailing    = "checksFailing"
	BlockerChecksPending    = "checksPending"
	BlockerNoChecks         = "noChecks"
)

// Blocker is a rule the pull request does not meet yet.
type Blocker struct {
	Code string `json:"code"`
	// Count and Required give the numbers of the approvals or the change
	// requests.
	Count    int `json:"count"`
	Required int `json:"required"`
}

// Status is where the automatic merge of a task stands.
type Status struct {
	TaskID    string    `json:"taskId"`
	State     string    `json:"state"`
	CheckedAt time.Time `json:"checkedAt"`
	Checking  bool      `json:"checking"`
	// Blockers are the rules not met at the latest check.
	Blockers       []Blocker `json:"blockers"`
	PullRequestURL string    `json:"pullRequestUrl"`
	// Problem says why the latest check or merge failed.
	Problem string `json:"problem"`
}
