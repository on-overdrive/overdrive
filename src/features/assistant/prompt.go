package assistant

import (
	"fmt"
	"strings"
)

// Kind is what the assistant helps to write.
type Kind string

// Kinds of help.
const (
	KindScript       Kind = "script"
	KindWorktreeHook Kind = "worktreeHook"
)

const scriptContext = `You help write a script the user runs on demand from Overdrive, a desktop application. It runs in the folder of the workspace on screen, or in the folder the user chose for it.`

const worktreeHookContext = `You help write the worktree hook of Overdrive, a desktop application: a script run in a new git worktree, by PowerShell on Windows and the login shell elsewhere unless another interpreter is named below, before the coding agent starts, stopping at the first error. The variables OVERDRIVE_REPOSITORY_PATH (the main checkout), OVERDRIVE_WORKTREE_PATH and OVERDRIVE_BRANCH are set. Typical uses are copying untracked files such as .env from the main checkout and installing dependencies.`

const answerRules = `Do not edit any file and do not run anything: only answer. Answer in the language of the request, with a short explanation followed by exactly one fenced code block holding the complete script, which replaces the current one. When you cannot write it without more information, ask your question and give no code block.`

// buildPrompt describes the task to the agent.
func buildPrompt(request Request, operatingSystem string, insideProject bool) string {
	parts := []string{scriptContext}
	if request.Kind == KindWorktreeHook {
		parts[0] = worktreeHookContext
	}
	parts = append(parts, "Operating system: "+operatingSystem+".")
	if request.Interpreter != "" {
		parts = append(parts, "The script runs with: "+request.Interpreter+".")
	}
	if insideProject {
		parts = append(parts, "You are in the repository of the project: read its files to fit the script to it.")
	}
	if current := strings.TrimSpace(request.Current); current != "" {
		parts = append(parts, fmt.Sprintf("Current script:\n```\n%s\n```", current))
	}
	parts = append(parts, answerRules, "Request:\n"+strings.TrimSpace(request.Question))
	return strings.Join(parts, "\n\n")
}
