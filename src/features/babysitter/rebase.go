package babysitter

import (
	"context"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

const originRemote = "origin"

// gitTimeout bounds the fetch, the rebase and the push of one check.
const gitTimeout = 2 * time.Minute

// Outcomes of an attempt to rebase a branch onto its base.
const (
	rebaseUpToDate  = "upToDate"
	rebaseDone      = "rebased"
	rebaseConflicts = "conflicts"
	// rebaseSkipped leaves the branch alone, for the reason given: changing
	// it could lose work.
	rebaseSkipped = "skipped"
)

// rebaseResult tells what an attempt to rebase did.
type rebaseResult struct {
	outcome string
	// reason explains a skip; files lists the conflicting files.
	reason string
	files  []string
	// baseSHA is the commit of the base the branch was compared with.
	baseSHA string
}

// runnerOf skips the hooks where an agent in a sandbox could write them: they
// would stop work nobody watches.
func runnerOf(worktreePath string) *gitcommand.Runner {
	runner := gitcommand.NewRunner(worktreePath)
	if gitcommand.Protected(worktreePath) {
		return runner.WithoutHooks()
	}
	return runner
}

// rebaseOntoBase fetches the branch and its base, and rebases the branch onto
// the base when it fell behind, then pushes it with a lease on the commit
// fetched. It stops short, leaving everything as it was, when the worktree
// holds changes, is in the middle of an operation, is on another branch, or
// is not at the commit pushed; and it aborts a rebase that conflicts.
func rebaseOntoBase(worktreePath string, branch string, base string) (rebaseResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()
	git := runnerOf(worktreePath)
	run := func(arguments ...string) (string, error) {
		output, err := git.Run(ctx, arguments...)
		return strings.TrimSpace(output), err
	}
	skip := func(reason string) (rebaseResult, error) {
		return rebaseResult{outcome: rebaseSkipped, reason: reason}, nil
	}

	if _, err := run("fetch", "--quiet", originRemote, base, branch); err != nil {
		return rebaseResult{}, err
	}
	baseReference := "refs/remotes/" + originRemote + "/" + base
	baseSHA, err := run("rev-parse", "--verify", baseReference)
	if err != nil {
		return skip("the base branch " + base + " is not on " + originRemote)
	}
	if _, err := run("merge-base", "--is-ancestor", baseSHA, "HEAD"); err == nil {
		return rebaseResult{outcome: rebaseUpToDate, baseSHA: baseSHA}, nil
	}

	if current, _ := run("rev-parse", "--abbrev-ref", "HEAD"); current != branch {
		return skip("the worktree is not on " + branch)
	}
	if gitcommand.OperationUnderWay(ctx, git) {
		return skip("a rebase, merge or cherry-pick is under way in the worktree")
	}
	if changes, err := run("status", "--porcelain", "--untracked-files=no"); err != nil || changes != "" {
		return skip("the worktree has uncommitted changes")
	}
	remoteSHA, err := run("rev-parse", "--verify", "refs/remotes/"+originRemote+"/"+branch)
	if err != nil {
		return skip("the branch is not pushed")
	}
	// Only what was pushed is rebased: commits the agent did not push yet
	// are its own to publish, and those pushed from elsewhere must not go.
	if headSHA, _ := run("rev-parse", "HEAD"); headSHA != remoteSHA {
		return skip("the worktree and the pushed branch differ")
	}

	if _, err := run("-c", "core.editor=true", "rebase", baseSHA); err != nil {
		conflicted := gitcommand.ConflictingFiles(ctx, git)
		_, _ = run("rebase", "--abort")
		if len(conflicted) == 0 && gitcommand.Protected(worktreePath) {
			// Its sandbox stopped it, or did not start: nothing to resolve.
			return rebaseResult{}, err
		}
		return rebaseResult{outcome: rebaseConflicts, files: conflicted, baseSHA: baseSHA}, nil
	}
	lease := "--force-with-lease=refs/heads/" + branch + ":" + remoteSHA
	if _, err := run("push", "--quiet", lease, originRemote, "HEAD:refs/heads/"+branch); err != nil {
		return rebaseResult{}, err
	}
	return rebaseResult{outcome: rebaseDone, baseSHA: baseSHA}, nil
}

// commitTime is when a commit of the branch was made, fetched first when
// the worktree lacks it.
func commitTime(worktreePath string, sha string) (time.Time, error) {
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()
	git := runnerOf(worktreePath)
	if _, err := git.Run(ctx, "cat-file", "-e", sha+"^{commit}"); err != nil {
		if _, err := git.Run(ctx, "fetch", "--quiet", originRemote); err != nil {
			return time.Time{}, err
		}
	}
	output, err := git.Run(ctx, "show", "-s", "--format=%cI", sha)
	if err != nil {
		return time.Time{}, err
	}
	return time.Parse(time.RFC3339, strings.TrimSpace(output))
}
