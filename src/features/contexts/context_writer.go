package contexts

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
)

// ContextDirectory is the directory of the worktree holding the files
// overdrive writes for the agent. It is excluded from git.
const ContextDirectory = ".overdrive"

const contextFileName = "context.md"

// RenderRequest holds what the context of a task is made of.
type RenderRequest struct {
	TaskTitle   string
	Branch      string
	BaseBranch  string
	Profile     *domain.ContextProfile
	TaskContext domain.TaskContext
	// OtherProjects are the names of the projects a change of this task may
	// also need, where the agent can start linked tasks; empty to say nothing.
	OtherProjects []string
	// SSHConnections are the names of the SSH connections the agent can ask
	// to use; empty to say nothing.
	SSHConnections []string
	// RunsApplication tells the agent to run the project through Overdrive.
	RunsApplication bool
}

// Render returns the Markdown context given to the agent, or an empty string
// when there is nothing to say beyond the task title.
func Render(request RenderRequest) string {
	var sections []string
	if request.Profile != nil && strings.TrimSpace(request.Profile.Instructions) != "" {
		sections = append(sections, "## Instructions\n\n"+strings.TrimSpace(request.Profile.Instructions))
	}
	if issue := strings.TrimSpace(request.TaskContext.IssueDescription); issue != "" {
		sections = append(sections, "## Issue\n\n"+issue)
	}
	if notes := strings.TrimSpace(request.TaskContext.Notes); notes != "" {
		sections = append(sections, "## Notes\n\n"+notes)
	}
	files := pinnedFiles(request)
	if len(files) > 0 {
		lines := make([]string, len(files))
		for index, file := range files {
			lines[index] = "- `" + file + "`"
		}
		sections = append(sections, "## Files to read first\n\n"+strings.Join(lines, "\n"))
	}
	if request.RunsApplication {
		sections = append(sections, runApplicationSection)
	}
	if len(request.OtherProjects) > 0 {
		sections = append(sections, linkedTasksSection(request.Branch, request.OtherProjects))
	}
	if len(request.SSHConnections) > 0 {
		sections = append(sections, sshConnectionsSection(request.SSHConnections))
	}
	if len(sections) == 0 {
		return ""
	}

	header := fmt.Sprintf("# Task: %s\n\nYou work on branch `%s`, created from `%s`, in a dedicated git worktree.",
		request.TaskTitle, request.Branch, request.BaseBranch)
	// A folder outside git, such as the home of a bot, has no branch.
	if request.Branch == "" {
		header = fmt.Sprintf("# Task: %s\n\nYou work in a folder outside git.", request.TaskTitle)
	}
	return header + "\n\n" + strings.Join(sections, "\n\n") + "\n"
}

// Write renders the context into the worktree and returns the path of the
// file, or an empty path when the task has no context.
func Write(worktreePath string, request RenderRequest) (string, error) {
	content := Render(request)
	path := filepath.Join(worktreePath, ContextDirectory, contextFileName)
	if content == "" {
		_ = os.Remove(path)
		return "", nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", fmt.Errorf("creating the context directory: %w", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return "", fmt.Errorf("writing the task context: %w", err)
	}
	return path, nil
}

// runApplicationSection has the agent run the project where the user sees it
// too, rather than hidden in a shell of its own.
const runApplicationSection = "## Running the application\n\n" +
	"To run the application of this project, because the user asks or to check a change, start it through Overdrive, " +
	"not in your own shell or in the background: the user then sees it in a Run tab.\n\n" +
	"```sh\n\"$OVERDRIVE_CLI\" app run\n```\n\n" +
	"It returns at once while the application keeps running, in place of its previous run. " +
	"It runs the command the user set for the project, or else one guessed from its files; " +
	"to run another, add it at the end, as in `app run -- npm run dev`. " +
	"That command becomes the run command of the project, behind the Run button, unless the user set one: " +
	"use paths relative to the worktree, and add `--save` before `--` only when the user asks to change the run command. " +
	"`\"$OVERDRIVE_CLI\" app logs` prints its latest output and whether it still runs, without waiting; `--lines 500` prints more. " +
	"`\"$OVERDRIVE_CLI\" app stop` stops it. " +
	"Commands that end by themselves, such as tests and builds, stay in your own shell."

// linkedTasksSection tells the agent how to change another project along
// with this one, through the command line of Overdrive.
func linkedTasksSection(branch string, projects []string) string {
	names := make([]string, len(projects))
	for index, project := range projects {
		names[index] = "`" + project + "`"
	}
	return "## Other projects\n\n" +
		"Overdrive also holds these projects: " + strings.Join(names, ", ") + ". " +
		"When this change needs one of them changed too, such as a library this project uses, " +
		"start a linked task there rather than editing its folder:\n\n" +
		"```sh\n\"$OVERDRIVE_CLI\" task create --project <name> --prompt \"<what to change and why>\" --wait\n```\n\n" +
		"It works on this same branch, `" + branch + "`, in its own worktree, and Overdrive shows both tasks as one change. " +
		"The JSON it prints holds the `worktreePath` of that worktree: point this project's dependency at it while both change. " +
		"If the branch already exists in that project, add `--existing-branch " + branch + "`."
}

// sshConnectionsSection tells the agent which hosts it can reach through
// Overdrive, and how.
func sshConnectionsSection(connections []string) string {
	names := make([]string, len(connections))
	for index, connection := range connections {
		names[index] = "`" + connection + "`"
	}
	return "## SSH connections\n\n" +
		"The user saved these SSH connections in Overdrive: " + strings.Join(names, ", ") + ". " +
		"To run a command on one of these hosts, copy files to or from it, or reach one of its ports, " +
		"use the `ssh_*` tools of the `overdrive` MCP server or, without them, `\"$OVERDRIVE_CLI\" ssh help`. " +
		"Do not run `ssh` yourself. Each use asks the user first: give the reason, and wait for the answer."
}

func pinnedFiles(request RenderRequest) []string {
	seen := map[string]bool{}
	files := []string{}
	add := func(candidates []string) {
		for _, file := range candidates {
			file = strings.TrimSpace(file)
			if file != "" && !seen[file] {
				seen[file] = true
				files = append(files, file)
			}
		}
	}
	if request.Profile != nil {
		add(request.Profile.Files)
	}
	add(request.TaskContext.PinnedFiles)
	return files
}
