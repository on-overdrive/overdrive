package sandboxexits

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Broker runs the commands of agents outside their sandbox, each once the
// user allowed it. The command line and the MCP server reach it.
type Broker struct {
	gatekeeper *Gatekeeper
	tasks      Tasks
}

// NewBroker returns the broker of the agents' requests.
func NewBroker(gatekeeper *Gatekeeper, tasks Tasks) *Broker {
	return &Broker{gatekeeper: gatekeeper, tasks: tasks}
}

// Run runs a command outside the sandbox once it is allowed. A command that
// ran and failed is a result, not an error.
func (broker *Broker) Run(ctx context.Context, request Request) (Result, error) {
	command := strings.TrimSpace(request.Command)
	if command == "" {
		return Result{}, failures.New(failures.KindInvalidInput, "give the command to run")
	}
	if hidesText(command) {
		return Result{}, failures.New(failures.KindInvalidInput, "the command holds characters the user would not see: write it without them")
	}
	if request.TaskID == "" || request.TerminalID == "" {
		return Result{}, failures.New(failures.KindInvalidInput, "only the agent of a task can leave its sandbox")
	}
	task, err := broker.tasks.Find(request.TaskID)
	if err != nil {
		return Result{}, err
	}
	// The command runs in the folder the user saw, whatever its links become.
	directory, err := filepath.EvalSymlinks(request.Directory)
	if err != nil || !filepath.IsAbs(directory) {
		return Result{}, failures.New(failures.KindInvalidInput, "the folder to run the command in does not exist")
	}
	err = broker.gatekeeper.Authorize(ctx, Exit{
		TaskID: task.ID, TaskTitle: task.Title, ProjectID: task.ProjectID, TerminalID: request.TerminalID,
		Command: command, Directory: placeOf(directory, task.WorktreePath), Reason: strings.TrimSpace(request.Reason),
	})
	if err != nil {
		return Result{}, err
	}
	return execute(ctx, command, directory, boundedTimeout(request.Timeout))
}

// hidesText tells whether a command holds control or formatting characters,
// such as those that reverse the text, which would show the user another
// command than the one that runs.
func hidesText(command string) bool {
	return strings.ContainsFunc(command, func(character rune) bool {
		return character != '\n' && character != '\t' && unicode.In(character, unicode.Cc, unicode.Cf)
	})
}

// placeOf is a directory as the user knows it: relative to the worktree, the
// same in every task of the project, or absolute outside it.
func placeOf(directory string, worktree string) string {
	if resolved, err := filepath.EvalSymlinks(worktree); err == nil {
		worktree = resolved
	}
	relative, err := filepath.Rel(worktree, directory)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(os.PathSeparator)) {
		return directory
	}
	return filepath.ToSlash(relative)
}
