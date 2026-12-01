// Package worktrees creates and removes the git worktree of each task, and
// prepares it: shared files and git exclusions.
package worktrees

// StartPointKind tells what a new task starts from.
type StartPointKind string

// Start point kinds.
const (
	// StartPointKindBase starts a new branch from the base branch of the
	// project.
	StartPointKindBase StartPointKind = "base"
	// StartPointKindRevision starts a new branch from a branch, a remote
	// branch or a commit.
	StartPointKindRevision StartPointKind = "revision"
	// StartPointKindExistingBranch checks out an existing local branch
	// instead of creating one.
	StartPointKindExistingBranch StartPointKind = "existingBranch"
)

// StartPoint is what the worktree of a new task is created from.
type StartPoint struct {
	Kind  StartPointKind `json:"kind"`
	Value string         `json:"value"`
}

// CreateRequest describes the worktree of a new task.
type CreateRequest struct {
	RepositoryPath string
	BaseBranch     string
	// Directory holds the worktrees; empty uses the default next to the
	// repository.
	Directory   string
	Title       string
	BranchName  string
	StartPoint  StartPoint
	SharedFiles []string
	// TakenPaths are not given to the new worktree, even when free on disk.
	TakenPaths []string
}

// Worktree is a created worktree.
type Worktree struct {
	Path       string `json:"path"`
	Branch     string `json:"branch"`
	StartPoint string `json:"startPoint"`
}

// ListedWorktree is an entry of `git worktree list`.
type ListedWorktree struct {
	Path     string `json:"path"`
	Head     string `json:"head"`
	Branch   string `json:"branch"`
	Bare     bool   `json:"bare"`
	Detached bool   `json:"detached"`
	Locked   bool   `json:"locked"`
	Prunable bool   `json:"prunable"`
}

// Branch is a branch a task can start from.
type Branch struct {
	Name   string `json:"name"`
	Remote bool   `json:"remote"`
}
