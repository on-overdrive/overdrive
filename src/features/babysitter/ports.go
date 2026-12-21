package babysitter

import "time"

// Task is what the babysitter needs of a task.
type Task struct {
	ID           string
	ProjectID    string
	Title        string
	WorktreePath string
	Branch       string
}

// TaskSource finds the tasks; found is false once a task is deleted.
type TaskSource interface {
	Task(taskID string) (task Task, found bool, err error)
}

// States of a pull request, as the forge reports them.
const (
	PullRequestOpen   = "open"
	PullRequestDraft  = "draft"
	PullRequestMerged = "merged"
	PullRequestClosed = "closed"
)

// Activity is what the pull request of a branch asks of its author.
type Activity struct {
	// Number is 0 when the branch has no pull request.
	Number       int
	URL          string
	State        string
	BaseBranch   string
	HeadSHA      string
	HasConflicts bool
	// ChecksFailing tells that a check of the latest commit failed;
	// ChecksPending that some still run.
	ChecksFailing bool
	ChecksPending bool
	FailingChecks []Check
	Feedback      []Feedback
}

// Check is a check of the latest commit.
type Check struct {
	Name string
	URL  string
}

// Feedback is a comment or a review of someone else than the account.
type Feedback struct {
	ID        string
	Author    string
	Body      string
	Path      string
	Line      int
	URL       string
	CreatedAt time.Time
}

// Forge reads the pull request of a branch on GitHub, GitLab or Gitea.
type Forge interface {
	Activity(projectID string, worktreePath string, branch string) (Activity, error)
}

// Agents reaches the agent of a task.
type Agents interface {
	// Busy tells that an agent of the task works or waits for an answer.
	Busy(taskID string) bool
	// SendPrompt types an instruction at the agent's prompt; false, without
	// an error, means it should be sent again later.
	SendPrompt(taskID string, prompt string) (bool, error)
}

// SettingsStore keeps the watches and the settings between launches.
type SettingsStore interface {
	Get(key string) (string, bool, error)
	Set(key string, value string) error
}
