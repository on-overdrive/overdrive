package reviews

// Review decisions of a pull request, from all its reviewers.
const (
	DecisionApproved         = "approved"
	DecisionChangesRequested = "changesRequested"
	DecisionCommented        = "commented"
	DecisionWaiting          = "waiting"
)

// States of one reviewer on a pull request.
const (
	ReviewerApproved         = "approved"
	ReviewerChangesRequested = "changesRequested"
	ReviewerCommented        = "commented"
	ReviewerRequested        = "requested"
	ReviewerNone             = "none"
)

// Roles of the account on a pull request of the board.
const (
	RoleAuthor   = "author"
	RoleReviewer = "reviewer"
)

// PullRequestBoard is every open pull request of the accounts on the
// connected forges, GitHub, GitLab and Gitea: the ones they wrote and the ones they
// are asked to review, assigned or have reviewed.
type PullRequestBoard struct {
	// Accounts are the logins the board was read with, one per forge.
	Accounts []BoardAccount     `json:"accounts"`
	Authored []BoardPullRequest `json:"authored"`
	ToReview []BoardPullRequest `json:"toReview"`
	// Problems are what could not be read, without hiding the rest.
	Problems []string `json:"problems"`
}

// BoardAccount is the login the board reads a forge with.
type BoardAccount struct {
	// Provider is github, gitlab or gitea.
	Provider string `json:"provider"`
	Host     string `json:"host"`
	Login    string `json:"login"`
}

// BoardPullRequest is an open pull request with where its review stands.
type BoardPullRequest struct {
	Repository Repository `json:"repository"`
	// ProjectID is the project whose origin is the repository, if any.
	ProjectID  string `json:"projectId"`
	Number     int    `json:"number"`
	Title      string `json:"title"`
	URL        string `json:"url"`
	Author     string `json:"author"`
	Branch     string `json:"branch"`
	BaseBranch string `json:"baseBranch"`
	Draft      bool   `json:"draft"`
	// HasConflicts tells that the forge cannot merge it as it is.
	HasConflicts bool   `json:"hasConflicts"`
	CreatedAt    string `json:"createdAt"`
	UpdatedAt    string `json:"updatedAt"`
	Comments     int    `json:"comments"`
	Additions    int    `json:"additions"`
	Deletions    int    `json:"deletions"`
	ChangedFiles int    `json:"changedFiles"`
	// Checks is the combined state of the checks of the latest commit, as a
	// build state.
	Checks string `json:"checks"`
	// ChecksSummary says it in a few words, such as "3 of 4 checks passed".
	ChecksSummary string `json:"checksSummary"`
	// FailingChecks names the checks that failed.
	FailingChecks []string `json:"failingChecks"`
	// ChecksURL is the page that lists the checks, if any.
	ChecksURL string     `json:"checksUrl"`
	Reviewers []Reviewer `json:"reviewers"`
	// Decision sums up the reviewers: approved, changesRequested, commented
	// or waiting.
	Decision         string `json:"decision"`
	Approvals        int    `json:"approvals"`
	ChangesRequested int    `json:"changesRequested"`
	// MyReview is the latest review of the account, or none.
	MyReview string `json:"myReview"`
	// MyReviewOutdated tells that commits came after the account's review.
	MyReviewOutdated bool `json:"myReviewOutdated"`
	// ReviewedByClaude tells that a review or a comment comes from Claude.
	ReviewedByClaude bool `json:"reviewedByClaude"`
	// LatestFeedback is the latest review or comment of someone else than
	// the account, if any.
	LatestFeedback *Feedback `json:"latestFeedback"`
}

// Reviewer is where one reviewer stands on a pull request.
type Reviewer struct {
	Login string `json:"login"`
	State string `json:"state"`
	// Outdated tells that commits came after this review.
	Outdated bool `json:"outdated"`
}

// Feedback names who spoke last on a pull request, and when.
type Feedback struct {
	Author string `json:"author"`
	At     string `json:"at"`
	// Kind is a review state, or "comment".
	Kind string `json:"kind"`
}
