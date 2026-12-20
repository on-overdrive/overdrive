package claudecode

import (
	"context"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/terminalhost"
)

const (
	// childLookupTimeout bounds the search of the processes of an agent.
	childLookupTimeout = 2 * time.Second
	// shellSnapshotFolder is in the command line of every shell Claude Code
	// starts: each first loads the settings of the user's own shell.
	shellSnapshotFolder = "/shell-snapshots/"
	// shellEvaluation comes before the command, quoted as one word.
	shellEvaluation = "&& eval "
)

// RunningShellCommands returns the commands a session runs in a shell now,
// its own and those the user typed after a "!", which its transcript holds
// only once they end. Windows does not tell them.
func (provider *Provider) RunningShellCommands(sessionIdentifier string) []string {
	session, found := provider.findRunningSession(sessionIdentifier)
	if !found || session.ProcessID <= 1 || runtime.GOOS == "windows" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), childLookupTimeout)
	defer cancel()
	// pgrep fails when the process has no child.
	output, err := exec.CommandContext(ctx, "pgrep", "-P", strconv.Itoa(session.ProcessID)).Output()
	if err != nil {
		return nil
	}
	commands := []string{}
	for _, field := range strings.Fields(string(output)) {
		processID, err := strconv.Atoi(field)
		if err != nil {
			continue
		}
		if command := evaluatedCommand(terminalhost.ProcessArguments(processID)); command != "" {
			commands = append(commands, command)
		}
	}
	return commands
}

// evaluatedCommand reads the command out of the command line of a shell
// Claude Code started, empty for another process.
func evaluatedCommand(arguments []string) string {
	if len(arguments) == 0 {
		return ""
	}
	script := arguments[len(arguments)-1]
	if !strings.Contains(script, shellSnapshotFolder) {
		return ""
	}
	_, evaluated, found := strings.Cut(script, shellEvaluation)
	if !found {
		return ""
	}
	return strings.TrimSpace(firstShellWord(evaluated))
}

// firstShellWord reads the first word of a script as a shell does, without
// its quotes.
func firstShellWord(script string) string {
	var word strings.Builder
	quote := rune(0)
	escaped := false
	for _, character := range script {
		switch {
		case escaped:
			// Between double quotes, a backslash only escapes a few characters.
			if quote == '"' && !strings.ContainsRune("\"\\$`", character) {
				word.WriteRune('\\')
			}
			word.WriteRune(character)
			escaped = false
		case character == '\\' && quote != '\'':
			escaped = true
		case quote != 0 && character == quote:
			quote = 0
		case quote == 0 && (character == '\'' || character == '"'):
			quote = character
		case quote == 0 && (character == ' ' || character == '\n' || character == '\t'):
			return word.String()
		default:
			word.WriteRune(character)
		}
	}
	return word.String()
}
