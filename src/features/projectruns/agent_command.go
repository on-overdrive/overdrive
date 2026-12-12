package projectruns

import (
	"path/filepath"
	"runtime"
	"strings"
)

// agentChoice marks a run command an agent configured. The agents may change
// it as they learn how the project runs, unlike one the user set.
const agentChoice = "agent"

// configureFromAgent makes the command an agent just ran the run command of
// the project, and reports whether it is now. It leaves alone the one the
// user set, unless the agent was asked to replace it.
func (service *Service) configureFromAgent(request AgentRunRequest, script string) (bool, error) {
	key := commandKey(request.ProjectID)
	saved := service.setting(key)
	if saved != "" && service.setting(key+choiceSuffix) != agentChoice && !request.Replace {
		return false, nil
	}
	command, portable := commandFromWorkspace(script, request.WorkspaceDirectory, request.CommandDirectory)
	if !portable {
		return false, nil
	}
	for _, setting := range []struct{ key, value string }{
		{key + interpreterSuffix, ""},
		{key + choiceSuffix, agentChoice},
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
