package agents

import (
	"os"
	"runtime"
	"strings"
)

// HookShellCommand returns the shell command line that reports a hook event
// to gouvern-ai, for agents whose hooks run through a shell.
func HookShellCommand(executable string, event string) string {
	return QuoteForShell(executable) + " hook " + event
}

// QuoteForShell quotes an argument for the shell agents run their hooks in.
func QuoteForShell(argument string) string {
	if runtime.GOOS == "windows" {
		return `"` + strings.ReplaceAll(argument, `"`, `\"`) + `"`
	}
	return "'" + strings.ReplaceAll(argument, "'", `'\''`) + "'"
}

// ReadContext returns the content of the rendered context file, or an empty
// string when the task has none.
func ReadContext(path string) string {
	if path == "" {
		return ""
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(content)
}

// ContextPrompt is the first message sent to agents without a system prompt
// option, pointing them at the context file of the task.
func ContextPrompt(contextFile string) string {
	return "Before anything else, read " + contextFile + ": it holds the instructions and context of this task. Then wait for my request."
}
