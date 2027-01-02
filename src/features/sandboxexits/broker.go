package sandboxexits

import (
	"context"
	"os"
	"path/filepath"
	"strings"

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
	directory, err := broker.Authorize(ctx, request)
	if err != nil {
		return Result{}, err
	}
	return execute(ctx, strings.TrimSpace(request.Command), directory, boundedTimeout(request.Timeout))
}

// Authorize returns once a command is allowed outside the sandbox, with the
// folder the user saw, for the caller to run it there whatever its links become.
func (broker *Broker) Authorize(ctx context.Context, request Request) (string, error) {
	exit, directory, err := broker.exitOf(request)
	if err != nil {
		return "", err
	}
	return directory, broker.gatekeeper.Authorize(ctx, exit)
}

// Allowed reports whether the user already allowed a command, without asking.
func (broker *Broker) Allowed(request Request) (bool, error) {
	exit, _, err := broker.exitOf(request)
	if err != nil {
		return false, err
	}
	return broker.gatekeeper.allowed(exit)
}

// exitOf is the request as the user sees it, and the folder it names.
func (broker *Broker) exitOf(request Request) (Exit, string, error) {
	command := strings.TrimSpace(request.Command)
	if command == "" {
		return Exit{}, "", failures.New(failures.KindInvalidInput, "give the command to run")
	}
	if request.TaskID == "" || request.TerminalID == "" {
		return Exit{}, "", failures.New(failures.KindInvalidInput, "only the agent of a task can leave its sandbox")
	}
	task, err := broker.tasks.Find(request.TaskID)
	if err != nil {
		return Exit{}, "", err
	}
	directory, err := filepath.EvalSymlinks(request.Directory)
	if err != nil || !filepath.IsAbs(directory) {
		return Exit{}, "", failures.New(failures.KindInvalidInput, "the folder to run the command in does not exist")
	}
	return Exit{
		TaskID: task.ID, TaskTitle: task.Title, ProjectID: task.ProjectID, TerminalID: request.TerminalID,
		Command: command, Directory: placeOf(directory, task.WorktreePath), Reason: strings.TrimSpace(request.Reason),
	}, directory, nil
}

// Confirm returns once the user agrees to an action other than a command of the
// sandbox. It may come from a command that names no agent.
func (broker *Broker) Confirm(ctx context.Context, exit Exit) error {
	exit, err := broker.titled(exit)
	if err != nil {
		return err
	}
	return broker.gatekeeper.Confirm(ctx, exit)
}

// AllowSetup returns once the user allows the setup script of a new worktree. An
// agent that runs the same script at the root of a worktree of the project needs
// the same permission, which they may give from now on.
func (broker *Broker) AllowSetup(ctx context.Context, exit Exit) error {
	exit, err := broker.titled(exit)
	if err != nil {
		return err
	}
	if exit.TerminalID == "" {
		return broker.gatekeeper.Confirm(ctx, exit)
	}
	return broker.gatekeeper.Authorize(ctx, exit)
}

// titled names the task of the agent that asks, if any.
func (broker *Broker) titled(exit Exit) (Exit, error) {
	if exit.TaskID == "" {
		return exit, nil
	}
	task, err := broker.tasks.Find(exit.TaskID)
	exit.TaskTitle = task.Title
	return exit, err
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
