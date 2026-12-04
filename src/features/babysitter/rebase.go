package babysitter

import (
	"context"
	"os"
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

// rebaseOntoBase fetches the branch and its base, and rebases the branch onto
// the base when it fell behind, then pushes it with a lease on the commit
// fetched. It stops short, leaving everything as it was, when the worktree
// holds changes, is in the middle of an operation, is on another branch, or
// is not at the commit pushed; and it aborts a rebase that conflicts.
func rebaseOntoBase(worktreePath string, branch string, base string) (rebaseResult, error) {
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()
	git := gitcommand.NewRunner(worktreePath)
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
	if operationUnderWay(run) {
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
		conflicted, _ := run("diff", "--name-only", "--diff-filter=U")
		_, _ = run("rebase", "--abort")
		return rebaseResult{outcome: rebaseConflicts, files: lines(conflicted), baseSHA: baseSHA}, nil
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
	git := gitcommand.NewRunner(worktreePath)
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

// operationUnderWay tells that git stopped in the middle of a rebase, a
// merge or a cherry-pick, which the agent may be resolving.
func operationUnderWay(run func(arguments ...string) (string, error)) bool {
	for _, marker := range []string{"rebase-merge", "rebase-apply", "MERGE_HEAD", "CHERRY_PICK_HEAD"} {
		path, err := run("rev-parse", "--path-format=absolute", "--git-path", marker)
		if err != nil {
			continue
		}
		if _, err := os.Stat(path); err == nil {
			return true
		}
	}
	return false
}

func lines(output string) []string {
	result := []string{}
	for line := range strings.SplitSeq(output, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			result = append(result, line)
		}
	}
	return result
}
