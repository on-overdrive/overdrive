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
	KindRunCommand   Kind = "runCommand"
)

const scriptContext = `You help write a script the user runs on demand from Overdrive, a desktop application. It runs in the folder of the workspace on screen, or in the folder the user chose for it.`

const worktreeHookContext = `You help write the worktree hook of Overdrive, a desktop application: a script run in a new git worktree, by PowerShell on Windows and the login shell elsewhere unless another interpreter is named below, before the coding agent starts, stopping at the first error. The variables OVERDRIVE_REPOSITORY_PATH (the main checkout), OVERDRIVE_WORKTREE_PATH and OVERDRIVE_BRANCH are set. Typical uses are copying untracked files such as .env from the main checkout and installing dependencies.`

const runCommandContext = `You help write the run command of a project in Overdrive, a desktop application: a script run in a terminal, in the folder of the workspace (a git worktree of the project), when the user presses Run, to start the project for development, such as a Spring Boot, Node.js, Go or Python server. It keeps running until the user stops it, and runs in a login shell, PowerShell on Windows, unless another interpreter is named below. Find how the project starts from its files: prefer the wrappers it ships (mvnw, gradlew), the package manager its lock file names and the scripts its manifest defines. Install the dependencies first only when the start needs them and they are missing.`

// Failure is how the current script ended when the user ran it.
type Failure struct {
	ExitCode int
	// Output is the end of what it printed, as plain text.
	Output string
}

const failureRules = `Find the cause in this output, then in the files, and fix the script. When the cause lies outside the script, such as a missing tool, a port already in use or a missing file, say what the user must do, and give the script only if it must change.`

const answerRules = `Do not edit any file and do not run anything: only answer. Answer in the language of the request, with a short explanation followed by exactly one fenced code block holding the complete script, which replaces the current one. When you cannot write it without more information, ask your question and give no code block.`

// buildPrompt describes the task to the agent.
func buildPrompt(request Request, operatingSystem string, insideProject bool, failure *Failure) string {
	parts := []string{scriptContext}
	switch request.Kind {
	case KindWorktreeHook:
		parts[0] = worktreeHookContext
	case KindRunCommand:
		parts[0] = runCommandContext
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
	if failure != nil {
		parts = append(parts, describeFailure(request.Kind, *failure), failureRules)
	}
	parts = append(parts, answerRules, "Request:\n"+strings.TrimSpace(request.Question))
	return strings.Join(parts, "\n\n")
}

// describeFailure tells how the current script ended. A run command that
// ends has failed whatever its exit code: it should keep running.
func describeFailure(kind Kind, failure Failure) string {
	ending := fmt.Sprintf("The user ran the current script and it failed with the exit code %d.", failure.ExitCode)
	if kind == KindRunCommand {
		ending = fmt.Sprintf("The user ran the current script and it stopped by itself with the exit code %d, while it should keep running.", failure.ExitCode)
	}
	output := strings.TrimSpace(failure.Output)
	if output == "" {
		return ending + " It printed nothing: its output is empty, nothing was left out."
	}
	return fmt.Sprintf("%s The end of what it printed:\n```\n%s\n```", ending, output)
}
