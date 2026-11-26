package domain

import (
	"strings"
	"time"
)

// Project is a folder registered in Overdrive, usually a git repository.
// A folder outside git still runs agents and terminals, without worktrees.
type Project struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Path          string `json:"path"`
	BaseBranch    string `json:"baseBranch"`
	GitRepository bool   `json:"gitRepository"`
	// Position orders the projects in the sidebar; pinned ones come first.
	Position  int       `json:"position"`
	Pinned    bool      `json:"pinned"`
	Hidden    bool      `json:"hidden"`
	CreatedAt time.Time `json:"createdAt"`
}

// ProjectConfiguration is read from the optional overdrive.yaml file at the
// root of a repository, so a team can version it.
type ProjectConfiguration struct {
	Worktree WorktreeConfiguration `json:"worktree" yaml:"worktree"`
}

// WorktreeConfiguration controls how worktrees of a project are prepared.
type WorktreeConfiguration struct {
	// Directory holds the worktrees. A relative path is resolved against the
	// repository. Empty means "<parent>/<repository>.worktrees".
	Directory string `json:"directory" yaml:"directory"`
	// SharedFiles are untracked files copied from the repository into every
	// new worktree, such as ".env".
	SharedFiles []string `json:"sharedFiles" yaml:"sharedFiles"`
	// SetupScript runs in a terminal of the task once the worktree exists.
	SetupScript string `json:"setupScript" yaml:"setupScript"`
}

// ProjectConfigurationFileName is the name of the configuration file at the
// root of a repository.
const ProjectConfigurationFileName = "overdrive.yaml"

// Validate reports whether the project has the fields every feature relies on.
func (project Project) Validate() error {
	if strings.TrimSpace(project.Path) == "" {
		return errEmptyField("project path")
	}
	if project.GitRepository && strings.TrimSpace(project.BaseBranch) == "" {
		return errEmptyField("project base branch")
	}
	return nil
}
