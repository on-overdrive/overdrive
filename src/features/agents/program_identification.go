package agents

import (
	"path/filepath"
	"strings"
)

// interpreters run agents written in JavaScript or Python, whose own name is
// the second argument.
var interpreters = map[string]bool{"node": true, "bun": true, "deno": true, "python": true, "python3": true}

// IdentifyAgent returns the provider whose executable runs the command line,
// such as claude-code for "claude --continue", or an empty string.
func (registry *Registry) IdentifyAgent(arguments []string) string {
	program := programName(arguments)
	if program == "" {
		return ""
	}
	registry.mutex.RLock()
	defer registry.mutex.RUnlock()
	for identifier, provider := range registry.providers {
		if programName([]string{provider.Descriptor().Executable}) == program {
			return identifier
		}
	}
	return ""
}

func programName(arguments []string) string {
	if len(arguments) == 0 {
		return ""
	}
	name := commandName(arguments[0])
	if interpreters[name] && len(arguments) > 1 {
		name = commandName(arguments[1])
	}
	return name
}

// commandName is the bare name of an executable: no folder, no extension
// such as ".js" or ".exe", no leading dash of a login shell.
func commandName(path string) string {
	name := strings.TrimPrefix(filepath.Base(path), "-")
	return strings.TrimSuffix(name, filepath.Ext(name))
}
