package tasks

import (
	"runtime"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Setting keys of the scripts run after a worktree is created.
const (
	globalWorktreeHookKey        = "worktrees.hook.global"
	projectWorktreeHookKeyPrefix = "worktrees.hook.project."
	// The interpreter of a hook is kept under the key of its script with
	// this suffix.
	worktreeHookInterpreterSuffix = ".interpreter"
)

// WorktreeHooks are the scripts run once a new worktree exists: one for
// every project, one per project, and the setup script of overdrive.yaml.
type WorktreeHooks struct {
	Global   string            `json:"global"`
	Projects map[string]string `json:"projects"`
	// GlobalInterpreter and ProjectInterpreters name the interpreter of each
	// hook, as the scripts do; empty runs it in the default shell.
	GlobalInterpreter   string            `json:"globalInterpreter"`
	ProjectInterpreters map[string]string `json:"projectInterpreters"`
	// RepositoryScripts are the setup scripts read from the overdrive.yaml
	// of each project, shown but edited in the repository.
	RepositoryScripts map[string]string `json:"repositoryScripts"`
}

// WorktreeHooks returns the hooks of every project.
func (orchestrator *Orchestrator) WorktreeHooks() (WorktreeHooks, error) {
	hooks := WorktreeHooks{
		Global:              orchestrator.setting(globalWorktreeHookKey),
		Projects:            map[string]string{},
		GlobalInterpreter:   orchestrator.setting(globalWorktreeHookKey + worktreeHookInterpreterSuffix),
		ProjectInterpreters: map[string]string{},
		RepositoryScripts:   map[string]string{},
	}
	projects, err := orchestrator.dependencies.Projects.List()
	if err != nil {
		return hooks, err
	}
	for _, project := range projects {
		if script := orchestrator.setting(projectWorktreeHookKeyPrefix + project.ID); script != "" {
			hooks.Projects[project.ID] = script
		}
		if interpreter := orchestrator.setting(projectWorktreeHookKeyPrefix + project.ID + worktreeHookInterpreterSuffix); interpreter != "" {
			hooks.ProjectInterpreters[project.ID] = interpreter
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
	return orchestrator.dependencies.Settings.Set(worktreeHookKey(projectID), strings.TrimSpace(script))
}

// SetWorktreeHookInterpreter chooses the interpreter of the hook of a
// project, or of every project when the project identifier is empty; empty
// runs it in the default shell.
func (orchestrator *Orchestrator) SetWorktreeHookInterpreter(projectID string, interpreter string) error {
	return orchestrator.dependencies.Settings.Set(worktreeHookKey(projectID)+worktreeHookInterpreterSuffix, strings.TrimSpace(interpreter))
}

func worktreeHookKey(projectID string) string {
	if projectID == "" {
		return globalWorktreeHookKey
	}
	return projectWorktreeHookKeyPrefix + projectID
}

// worktreeScript is what runs after the worktree of a project is created:
// the global hook, the project hook and the overdrive.yaml setup script, in
// that order, stopping at the first failure. Empty when there is none. It
// runs in the default shell, which starts the hook that has an interpreter
// of its own from a file.
func (orchestrator *Orchestrator) worktreeScript(taskID string, project domain.Project, repositoryScript string) string {
	hooks := []struct{ name, key, script string }{
		{"global", globalWorktreeHookKey, orchestrator.setting(globalWorktreeHookKey)},
		{"project", worktreeHookKey(project.ID), orchestrator.setting(worktreeHookKey(project.ID))},
		{"repository", "", strings.TrimSpace(repositoryScript)},
	}
	windows := runtime.GOOS == "windows"
	var parts []string
	for _, hook := range hooks {
		if hook.script == "" {
			continue
		}
		interpreter := ""
		if hook.key != "" {
			interpreter = orchestrator.setting(hook.key + worktreeHookInterpreterSuffix)
		}
		if interpreter == "" {
			parts = append(parts, hook.script)
			continue
		}
		parts = append(parts, orchestrator.interpretedHook(interpreter, "worktree-hook-"+hook.name+"-"+taskID, hook.script, windows))
	}
	if len(parts) == 0 {
		return ""
	}
	if windows {
		return "$ErrorActionPreference = 'Stop'\n" + strings.Join(parts, "\n")
	}
	return "set -e\n" + strings.Join(parts, "\n")
}

// interpretedHook is the line of the default shell that runs a hook with its
// interpreter, and stops the setup when it fails; when the interpreter
// cannot run, the line says why and stops it.
func (orchestrator *Orchestrator) interpretedHook(interpreter string, name string, script string, windows bool) string {
	var command []string
	var err error = failures.New(failures.KindExecutableMissing, "no interpreter can run the worktree hooks")
	if orchestrator.dependencies.Interpreters != nil {
		command, err = orchestrator.dependencies.Interpreters.Command(interpreter, name, script)
	}
	if err != nil {
		message := "The worktree hook could not start: " + readableError(err)
		if windows {
			return "Write-Error " + powerShellQuoted(message) + "\nexit 1"
		}
		return "echo " + shellQuoted(message) + " >&2\nexit 1"
	}
	quoted := make([]string, len(command))
	for index, argument := range command {
		if windows {
			quoted[index] = powerShellQuoted(argument)
		} else {
			quoted[index] = shellQuoted(argument)
		}
	}
	if windows {
		// A failing program raises no error in PowerShell: its exit code is checked.
		return "& " + strings.Join(quoted, " ") + "\nif ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }"
	}
	return strings.Join(quoted, " ")
}

func powerShellQuoted(text string) string {
	return "'" + strings.ReplaceAll(text, "'", "''") + "'"
}

func shellQuoted(text string) string {
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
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
