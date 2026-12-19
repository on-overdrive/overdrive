package domain

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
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
	Position int  `json:"position"`
	Pinned   bool `json:"pinned"`
	Hidden   bool `json:"hidden"`
	// GroupID is the group the project sits in; empty when ungrouped.
	GroupID string `json:"groupId"`
	// AvatarColor and AvatarLetter customise the square shown before the
	// project name; empty values give a color and letter from the name.
	AvatarColor  string `json:"avatarColor"`
	AvatarLetter string `json:"avatarLetter"`
	// ClaudeAccount is the Claude account the agents of the project use; empty
	// for the default one of Claude Code.
	ClaudeAccount string    `json:"claudeAccount"`
	CreatedAt     time.Time `json:"createdAt"`
}

// ProjectGroup gathers projects in the sidebar. Groups and ungrouped projects
// share one Position order; pinned groups come first.
type ProjectGroup struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	Position  int       `json:"position"`
	Pinned    bool      `json:"pinned"`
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

// maximumAvatarLetters keeps the avatar of a project readable.
const maximumAvatarLetters = 2

// ValidateAvatar reports whether a project avatar can be shown: a color
// written "#rrggbb" and at most two letters, both optional.
func ValidateAvatar(color string, letter string) error {
	if err := ValidateColor(color); err != nil {
		return err
	}
	if utf8.RuneCountInString(letter) > maximumAvatarLetters {
		return errInvalidField("the avatar holds at most two letters")
	}
	return nil
}

// ValidateColor reports whether the color is empty or written "#rrggbb".
func ValidateColor(color string) error {
	if color != "" && !hexadecimalColor.MatchString(color) {
		return errInvalidField("the color must look like #3b82f6")
	}
	return nil
}

var hexadecimalColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
