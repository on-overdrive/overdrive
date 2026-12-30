package checks

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

const (
	// gitTimeLimit bounds the fetches, the merge and the push, each.
	gitTimeLimit  = 2 * time.Minute
	defaultRemote = "origin"
)

// BaseResult tells what bringing the latest base into a branch gave.
type BaseResult string

// Base results; empty without a base to bring in.
const (
	BaseUpToDate BaseResult = "upToDate"
	BaseMerged   BaseResult = "merged"
	// BaseConflicts tells that the merge met conflicts and was undone.
	BaseConflicts BaseResult = "conflicts"
	// BaseBlocked tells that the worktree holds changes, or is in the middle of
	// an operation, which a merge could lose.
	BaseBlocked BaseResult = "blocked"
)

// Base is the base of a branch, and what bringing it in gave.
type Base struct {
	Result BaseResult
	// Branch is the base, such as origin/main.
	Branch string
	// Stale tells that its remote could not be reached: it may be older.
	Stale bool
	// Files are those in conflict.
	Files []string
	// Unpushed tells that the branch holds a merge its remote lacks.
	Unpushed bool

	// pushed tells that the remote had the whole branch before the merge.
	pushed bool
}

// stops reports whether the work has to change before it can be checked.
func (base Base) stops() bool {
	return base.Result == BaseConflicts || base.Result == BaseBlocked
}

// branchGit runs git in the worktree of a branch.
type branchGit struct {
	runner *gitcommand.Runner
	branch string
}

func (git branchGit) run(ctx context.Context, arguments ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, gitTimeLimit)
	defer cancel()
	output, err := git.runner.Run(ctx, arguments...)
	return strings.TrimSpace(output), err
}

func (git branchGit) commit(ctx context.Context, reference string) string {
	hash, err := git.run(ctx, "rev-parse", "--verify", "--quiet", "--end-of-options", reference+"^{commit}")
	if err != nil {
		return ""
	}
	return hash
}

// bringBase merges the latest state of the first base there is into the branch
// of a worktree. It leaves the branch as it was when that meets conflicts.
func bringBase(ctx context.Context, directory string, candidates []string) (Base, error) {
	git := branchGit{runner: gitcommand.NewRunner(directory)}
	branch, err := git.run(ctx, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		// A commit checked out without a branch, or no commit: nothing to update.
		return Base{}, ctx.Err()
	}
	git.branch = branch
	base, reference, err := git.findBase(ctx, candidates)
	if err != nil || reference == "" {
		return base, err
	}
	if _, err := git.run(ctx, "merge-base", "--is-ancestor", reference, "HEAD"); err == nil {
		base.Result = BaseUpToDate
		return base, nil
	}
	changes, err := git.run(ctx, "status", "--porcelain", "--untracked-files=no")
	if err != nil {
		return base, err
	}
	if changes != "" || gitcommand.OperationUnderWay(ctx, git.runner) {
		base.Result = BaseBlocked
		return base, nil
	}
	base.pushed = git.isPushed(ctx)
	if err := ctx.Err(); err != nil {
		return base, err
	}
	// Once started, the merge ends or is undone, even for a task that moves.
	return git.merge(context.WithoutCancel(ctx), base)
}

// findBase returns the first base that is a branch other than the one checked
// out, as its remote has it now, or else as it is here.
func (git branchGit) findBase(ctx context.Context, candidates []string) (Base, string, error) {
	listed, err := git.run(ctx, "remote")
	if err != nil {
		return Base{}, "", err
	}
	remotes := strings.Fields(listed)
	for _, candidate := range candidates {
		remote, name := splitBranch(candidate, remotes)
		if name == "" || name == git.branch || strings.HasPrefix(name, "-") {
			continue
		}
		if remote != "" {
			tracking := remote + "/" + name
			stale := false
			if _, err := git.run(ctx, "fetch", "--quiet", remote, "+refs/heads/"+name+":refs/remotes/"+tracking); err != nil {
				// A branch deleted on the remote is no base; without a network, the
				// copy here is the best there is.
				_, reachError := git.run(ctx, "ls-remote", "--quiet", remote, "HEAD")
				stale = reachError != nil
			}
			if err := ctx.Err(); err != nil {
				return Base{}, "", err
			}
			if reference := "refs/remotes/" + tracking; git.commit(ctx, reference) != "" {
				return Base{Branch: tracking, Stale: stale}, reference, nil
			}
		}
		if reference := "refs/heads/" + name; git.commit(ctx, reference) != "" {
			return Base{Branch: name}, reference, nil
		}
	}
	return Base{}, "", ctx.Err()
}

// splitBranch tells the remote of a branch: the one its name starts with, else
// the usual one. Without any remote, it is empty.
func splitBranch(branch string, remotes []string) (remote string, name string) {
	for _, remote := range remotes {
		if name, found := strings.CutPrefix(branch, remote+"/"); found {
			return remote, name
		}
	}
	if len(remotes) == 0 || slices.Contains(remotes, defaultRemote) {
		if len(remotes) == 0 {
			return "", branch
		}
		return defaultRemote, branch
	}
	return remotes[0], branch
}

// isPushed reports whether the remote has the branch as it is.
func (git branchGit) isPushed(ctx context.Context) bool {
	output, err := git.run(ctx, "ls-remote", "--quiet", defaultRemote, "refs/heads/"+git.branch)
	hash, _, _ := strings.Cut(output, "\t")
	return err == nil && hash != "" && hash == git.commit(ctx, "HEAD")
}

func (git branchGit) merge(ctx context.Context, base Base) (Base, error) {
	_, err := git.run(ctx, "-c", "core.editor=true", "merge", "--no-edit", base.Branch)
	if err == nil {
		base.Result, base.Unpushed = BaseMerged, true
		return base, nil
	}
	base.Files = gitcommand.ConflictingFiles(ctx, git.runner)
	if git.commit(ctx, "MERGE_HEAD") != "" {
		if _, abortError := git.run(ctx, "merge", "--abort"); abortError != nil {
			slog.Error("undoing the merge of a base", "base", base.Branch, "error", abortError)
		}
	}
	if len(base.Files) == 0 {
		return base, err
	}
	base.Result = BaseConflicts
	return base, nil
}

// publish pushes the merge of a base to a remote that had the whole branch, and
// never by force.
func (base *Base) publish(ctx context.Context, directory string) {
	if base.Result != BaseMerged || !base.pushed {
		return
	}
	git := branchGit{runner: gitcommand.NewRunner(directory)}
	branch, err := git.run(ctx, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err == nil {
		_, err = git.run(ctx, "push", "--quiet", defaultRemote, "HEAD:refs/heads/"+branch)
	}
	if err != nil {
		slog.Warn("pushing the merge of a base", "base", base.Branch, "error", err)
		return
	}
	base.Unpushed = false
}
