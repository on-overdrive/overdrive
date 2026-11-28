package tasks

import (
	"runtime"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
)

// Setting keys of the scripts run after a worktree is created.
const (
	globalWorktreeHookKey        = "worktrees.hook.global"
	projectWorktreeHookKeyPrefix = "worktrees.hook.project."
)

// WorktreeHooks are the scripts run once a new worktree exists: one for
// every project, one per project, and the setup script of overdrive.yaml.
type WorktreeHooks struct {
	Global   string            `json:"global"`
	Projects map[string]string `json:"projects"`
	// RepositoryScripts are the setup scripts read from the overdrive.yaml
	// of each project, shown but edited in the repository.
	RepositoryScripts map[string]string `json:"repositoryScripts"`
}

// WorktreeHooks returns the hooks of every project.
func (orchestrator *Orchestrator) WorktreeHooks() (WorktreeHooks, error) {
	hooks := WorktreeHooks{
		Global:            orchestrator.setting(globalWorktreeHookKey),
		Projects:          map[string]string{},
		RepositoryScripts: map[string]string{},
	}
	projects, err := orchestrator.dependencies.Projects.List()
	if err != nil {
		return hooks, err
	}
	for _, project := range projects {
		if script := orchestrator.setting(projectWorktreeHookKeyPrefix + project.ID); script != "" {
			hooks.Projects[project.ID] = script
		}
		if configuration, err := orchestrator.dependencies.Projects.LoadConfiguration(project.Path); err == nil {
			if script := strings.TrimSpace(configuration.Worktree.SetupScript); script != "" {
				hooks.RepositoryScripts[project.ID] = script
			}
		}
	}
	return hooks, nil
}

// SetWorktreeHook sets the hook of a project, or of every project when the
// project identifier is empty; an empty script removes it.
func (orchestrator *Orchestrator) SetWorktreeHook(projectID string, script string) error {
	key := globalWorktreeHookKey
	if projectID != "" {
		key = projectWorktreeHookKeyPrefix + projectID
	}
	return orchestrator.dependencies.Settings.Set(key, strings.TrimSpace(script))
}

// worktreeScript is what runs after the worktree of a project is created:
// the global hook, the project hook and the overdrive.yaml setup script, in
// that order, stopping at the first failure. Empty when there is none.
func (orchestrator *Orchestrator) worktreeScript(project domain.Project, repositoryScript string) string {
	var parts []string
	for _, script := range []string{
		orchestrator.setting(globalWorktreeHookKey),
		orchestrator.setting(projectWorktreeHookKeyPrefix + project.ID),
		strings.TrimSpace(repositoryScript),
	} {
		if script != "" {
			parts = append(parts, script)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	if runtime.GOOS == "windows" {
		return "$ErrorActionPreference = 'Stop'\n" + strings.Join(parts, "\n")
	}
	return "set -e\n" + strings.Join(parts, "\n")
}

// worktreeHookEnvironment tells a hook where it runs.
func worktreeHookEnvironment(task domain.Task, project domain.Project) map[string]string {
	return map[string]string{
		"OVERDRIVE_WORKTREE_PATH":   task.WorktreePath,
		"OVERDRIVE_REPOSITORY_PATH": project.Path,
		"OVERDRIVE_BRANCH":          task.Branch,
		"OVERDRIVE_BASE_BRANCH":     project.BaseBranch,
		"OVERDRIVE_PROJECT_NAME":    project.Name,
		"OVERDRIVE_TASK_TITLE":      task.Title,
	}
}

func (orchestrator *Orchestrator) setting(key string) string {
	value, found, err := orchestrator.dependencies.Settings.Get(key)
	if err != nil || !found {
		return ""
	}
	return strings.TrimSpace(value)
}
