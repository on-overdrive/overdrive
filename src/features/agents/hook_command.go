package agents

import (
	"os"
	"runtime"
	"strings"
)

// HookShellCommand returns the shell command line that reports a hook event
// to overdrive, for agents whose hooks run through a shell.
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

// FirstPrompt is the first message of agents without a system prompt option:
// the prompt of the request after a pointer to the context file, or that
// pointer alone, or nothing.
func FirstPrompt(request LaunchRequest) string {
	switch {
	case request.ContextFile == "":
		return request.Prompt
	case request.Prompt == "":
		return ContextPrompt(request.ContextFile)
	default:
		return "Before anything else, read " + request.ContextFile + ": it holds the instructions and context of this task. Then do this:\n\n" + request.Prompt
	}
}
