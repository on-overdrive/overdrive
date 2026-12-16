package automerge

// Task is what the automatic merge needs of a task.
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

// States of the checks of a commit.
const (
	ChecksPassing = "passing"
	ChecksFailing = "failing"
	ChecksPending = "pending"
	ChecksNone    = "none"
)

// PullRequest is where the pull request of a branch stands.
type PullRequest struct {
	// Number is 0 when the branch has no pull request.
	Number           int
	URL              string
	State            string
	HeadSHA          string
	HasConflicts     bool
	Checks           string
	Approvals        int
	ChangesRequested int
}

// MergeRequest merges the pull request of a branch, if the branch is still
// at HeadSHA.
type MergeRequest struct {
	ProjectID    string
	WorktreePath string
	Branch       string
	Number       int
	HeadSHA      string
	Method       string
	DeleteBranch bool
}

// Forge reads and merges pull requests on GitHub, GitLab or Gitea.
type Forge interface {
	PullRequest(projectID string, worktreePath string, branch string) (PullRequest, error)
	Merge(request MergeRequest) error
}

// SettingsStore keeps the rules and the tasks to merge between launches.
type SettingsStore interface {
	Get(key string) (string, bool, error)
	Set(key string, value string) error
}
