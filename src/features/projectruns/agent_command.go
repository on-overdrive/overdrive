package projectruns

import (
	"path/filepath"
	"runtime"
	"strings"
)

// Who chose the run command, besides the user. The agents may change the one of
// an agent as they learn how the project runs, unlike one the user set.
const (
	// agentChoice was noted before Overdrive told the agents in a sandbox from
	// the others.
	agentChoice          = "agent"
	freeAgentChoice      = "freeAgent"
	sandboxedAgentChoice = "sandboxedAgent"
)

// unchecked tells whether an agent in a sandbox may have written the run
// command, which the user did not save since.
func (service *Service) unchecked(projectID string) (bool, error) {
	key := commandKey(projectID)
	if service.setting(key) == "" {
		return false, nil
	}
	switch service.setting(key + choiceSuffix) {
	case sandboxedAgentChoice:
		return true, nil
	case agentChoice:
		return service.projects.Sandboxed(projectID)
	default:
		return false, nil
	}
}

// configureFromAgent makes the command an agent just ran the run command of
// the project, and reports whether it is now. It leaves alone the one the
// user set, unless the agent was asked to replace it.
func (service *Service) configureFromAgent(request AgentRunRequest, script string) (bool, error) {
	key := commandKey(request.ProjectID)
	saved := service.setting(key)
	if saved != "" && service.setting(key+choiceSuffix) == "" && !request.Replace {
		return false, nil
	}
	command, portable := commandFromWorkspace(script, request.WorkspaceDirectory, request.CommandDirectory)
	if !portable {
		return false, nil
	}
	choice := freeAgentChoice
	if request.Sandbox != nil {
		choice = sandboxedAgentChoice
	}
	for _, setting := range []struct{ key, value string }{
		{key + interpreterSuffix, ""},
		{key + choiceSuffix, choice},
		{key, command},
	} {
		if err := service.settings.Set(setting.key, setting.value); err != nil {
			return false, err
		}
	}
	return true, nil
}

// commandFromWorkspace rewrites a command run in a folder of a workspace to
// run from its root, where the run command does. It reports false for one
// that works in this workspace only, the others being in other folders.
func commandFromWorkspace(script string, workspace string, directory string) (string, bool) {
	root := resolvedPath(workspace)
	if strings.Contains(script, workspace) || strings.Contains(script, root) {
		return "", false
	}
	if directory == "" {
		return script, true
	}
	relative, err := filepath.Rel(root, resolvedPath(directory))
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", false
	}
	if relative == "." {
		return script, true
	}
	if runtime.GOOS == "windows" {
		return "cd '" + strings.ReplaceAll(relative, "'", "''") + "'; " + script, true
	}
	return "cd '" + strings.ReplaceAll(relative, "'", `'\''`) + "' && " + script, true
}

func resolvedPath(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return filepath.Clean(path)
}
