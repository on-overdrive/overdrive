package worktrees

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

const worktreeFolderMode = 0o755

// checkout is a worktree to add.
type checkout struct {
	path   string
	branch string
	// startPoint is where a new branch starts; empty for a branch that exists.
	startPoint string
	// follows tells that the new branch has its start point as upstream.
	follows bool
}

// checkOut adds a worktree. Where an agent in a sandbox could write, no hook
// runs, and the filters of the repository only do in a sandbox.
func checkOut(ctx context.Context, runner *gitcommand.Runner, wanted checkout) error {
	if gitcommand.Protected(runner.WorkingDirectory()) {
		return checkOutProtected(ctx, runner, wanted)
	}
	arguments := []string{"worktree", "add"}
	switch {
	case wanted.startPoint == "":
		arguments = append(arguments, wanted.path, wanted.branch)
	case wanted.follows:
		arguments = append(arguments, "--track", "-b", wanted.branch, wanted.path, wanted.startPoint)
	default:
		arguments = append(arguments, "--no-track", "-b", wanted.branch, wanted.path, wanted.startPoint)
	}
	_, err := runner.Run(ctx, arguments...)
	return err
}

// checkOutProtected adds the worktree first, then its files, then its upstream:
// each needs other rights.
func checkOutProtected(ctx context.Context, runner *gitcommand.Runner, wanted checkout) error {
	_, err := os.Stat(wanted.path)
	existed := err == nil
	// A sandbox only opens a folder that exists. Where an agent may have left
	// links, it opens one that holds it, and git makes this one.
	if !gitcommand.Exposed(filepath.Dir(wanted.path)) {
		if err := os.MkdirAll(wanted.path, worktreeFolderMode); err != nil {
			return err
		}
	}
	arguments := []string{"worktree", "add", "--no-checkout"}
	if wanted.startPoint == "" {
		arguments = append(arguments, wanted.path, wanted.branch)
	} else {
		arguments = append(arguments, "--no-track", "-b", wanted.branch, wanted.path, wanted.startPoint)
	}
	writing := changing(runner, wanted.path)
	if _, err := writing.Run(ctx, arguments...); err != nil {
		if !existed {
			// Only an empty folder goes.
			_ = os.Remove(wanted.path)
		}
		return err
	}
	if err := gitcommand.NewRunner(wanted.path).CheckOut(ctx); err != nil {
		// As git does when it cannot write the files. The branch stays.
		_, removalError := writing.Run(ctx, "worktree", "remove", "--force", wanted.path)
		if !existed && removalError != nil {
			removalError = removeLeftover(wanted.path, true)
		}
		return errors.Join(err, removalError)
	}
	if wanted.follows {
		_, err = runner.Run(ctx, "branch", "--set-upstream-to="+wanted.startPoint, wanted.branch)
		return err
	}
	return nil
}

// changing returns what adds or removes a worktree from its repository.
func changing(runner *gitcommand.Runner, worktreePath string) *gitcommand.Runner {
	if !gitcommand.Protected(runner.WorkingDirectory()) {
		return runner
	}
	return runner.WithoutHooks().Writing(worktreePath)
}
