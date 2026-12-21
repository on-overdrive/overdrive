// Package reviews tells where a branch stands on its forge and its build
// servers: its pull request on GitHub, GitLab or Gitea, and its builds
// on GitHub Actions, GitLab CI/CD or Jenkins, and the quality gate and issues
// of its Sonar analysis. It opens pull requests and starts Jenkins builds.
package reviews

// Providers a repository or a build comes from.
const (
	ProviderGitHub  = "github"
	ProviderGitLab  = "gitlab"
	ProviderGitea   = "gitea"
	ProviderJenkins = "jenkins"
	ProviderSonar   = "sonar"
)

// States of a pull request.
const (
	PullRequestOpen   = "open"
	PullRequestDraft  = "draft"
	PullRequestMerged = "merged"
	PullRequestClosed = "closed"
)

// States of a build, worst first when several are summed up.
const (
	BuildFailing  = "failing"
	BuildRunning  = "running"
	BuildPending  = "pending"
	BuildUnstable = "unstable"
	BuildAborted  = "aborted"
	BuildPassing  = "passing"
	BuildNone     = "none"
)

// Repository is the repository of the origin remote on its forge.
type Repository struct {
	// Provider is github, gitlab or gitea, or empty for a forge Overdrive does not
	// know, in which case only Jenkins can report builds.
	Provider string `json:"provider"`
	Host     string `json:"host"`
	Owner    string `json:"owner"`
	Name     string `json:"name"`
	URL      string `json:"url"`
}

// PullRequest is the pull request of a branch.
type PullRequest struct {
	Number     int    `json:"number"`
	Title      string `json:"title"`
	State      string `json:"state"`
	URL        string `json:"url"`
	BaseBranch string `json:"baseBranch"`
	Author     string `json:"author"`
	// MergedAt is when it was merged, in RFC 3339; empty when it was not.
	MergedAt string `json:"mergedAt"`
}

// Build is the last build of a branch on a build server.
type Build struct {
	Provider string `json:"provider"`
	Name     string `json:"name"`
	Status   string `json:"status"`
	// Summary says it in a few words, such as "3 of 4 checks passed".
	Summary string `json:"summary"`
	URL     string `json:"url"`
	// CanRestart tells that Overdrive can start it again.
	CanRestart bool `json:"canRestart"`
}

// Review is where a branch stands: its repository, its pull request if it
// has one, and its builds. Problems are what could not be read, such as a
// refused token, without hiding the rest.
type Review struct {
	Repository Repository `json:"repository"`
	// Account is the login the forge was read with, empty when its server has
	// no other account.
	Account     string       `json:"account"`
	PullRequest *PullRequest `json:"pullRequest"`
	Builds      []Build      `json:"builds"`
	// CanOpenPullRequest tells that the forge is known and connected.
	CanOpenPullRequest bool     `json:"canOpenPullRequest"`
	Problems           []string `json:"problems"`
}

// ReviewRequest names the branch of a workspace.
type ReviewRequest struct {
	// TaskID names the task of the workspace, to tell when one of its builds
	// ends; empty to only read.
	TaskID       string `json:"taskId,omitempty"`
	ProjectID    string `json:"projectId"`
	WorktreePath string `json:"worktreePath"`
	Branch       string `json:"branch"`
}

// PullRequestRequest opens a pull request for the branch of a workspace.
type PullRequestRequest struct {
	ProjectID    string `json:"projectId"`
	WorktreePath string `json:"worktreePath"`
	Branch       string `json:"branch"`
	BaseBranch   string `json:"baseBranch"`
	Title        string `json:"title"`
	Body         string `json:"body"`
	Draft        bool   `json:"draft"`
}

// BuildRequest starts the Jenkins job of a project for a branch.
type BuildRequest struct {
	ProjectID string `json:"projectId"`
	Branch    string `json:"branch"`
	// PullRequestNumber is the open pull request of the branch, whose job
	// builds instead of the branch job; 0 without one.
	PullRequestNumber int `json:"pullRequestNumber"`
}
