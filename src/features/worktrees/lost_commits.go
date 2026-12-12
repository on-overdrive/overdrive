package worktrees

import (
	"context"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

// countLostCommits counts the commits deleting a branch would lose: those on
// no remote and not merged in the base branch. A pull request merged by a
// squash or a rebase leaves other commits in the base than those of the
// branch, so the changes are compared, not only the commits.
func countLostCommits(ctx context.Context, runner *gitcommand.Runner, baseBranch string, branch string) (int, error) {
	output, err := runner.Run(ctx, "rev-list", baseBranch+".."+branch, "--not", "--remotes")
	if err != nil {
		return 0, err
	}
	lost := map[string]bool{}
	for _, commit := range strings.Fields(output) {
		lost[commit] = true
	}
	for _, base := range basesOf(ctx, runner, baseBranch) {
		if len(lost) == 0 {
			break
		}
		if holdsChanges(ctx, runner, base, branch) {
			return 0, nil
		}
		for _, commit := range commitsAppliedIn(ctx, runner, base, branch) {
			delete(lost, commit)
		}
	}
	return len(lost), nil
}

// basesOf returns the base branch and its copies on the remotes, which are
// often ahead of it: a pull request is merged there first.
func basesOf(ctx context.Context, runner *gitcommand.Runner, baseBranch string) []string {
	output, _ := runner.Run(ctx, "for-each-ref", "--format=%(refname)", "refs/remotes/*/"+baseBranch)
	return append(strings.Fields(output), baseBranch)
}

// holdsChanges reports whether a base has all the changes of a branch, as
// after a squash: merging the branch would change nothing, or one commit of
// the base makes the same changes as the whole branch, even if later ones
// touched them again.
func holdsChanges(ctx context.Context, runner *gitcommand.Runner, base string, branch string) bool {
	forkPoint := firstLineOf(ctx, runner, "merge-base", base, branch)
	branchTree := firstLineOf(ctx, runner, "rev-parse", branch+"^{tree}")
	if forkPoint == "" || branchTree == "" {
		return false
	}
	// Commits that undo each other change nothing, which no base can hold.
	if branchTree == firstLineOf(ctx, runner, "rev-parse", forkPoint+"^{tree}") {
		return false
	}
	// Git older than 2.38 cannot merge without a worktree, and says nothing.
	merged := firstLineOf(ctx, runner, "merge-tree", "--write-tree", base, branch)
	if merged != "" && merged == firstLineOf(ctx, runner, "rev-parse", base+"^{tree}") {
		return true
	}
	// The commit is on no branch: git removes it in time.
	squashed := firstLineOf(ctx, runner, "-c", "user.name=overdrive", "-c", "user.email=overdrive@localhost",
		"commit-tree", branchTree, "-p", forkPoint, "-m", "squashed "+branch)
	return squashed != "" && len(commitsAppliedIn(ctx, runner, base, squashed)) > 0
}

// commitsAppliedIn returns the commits of a branch whose changes a commit of
// the base makes too, as after a rebase.
func commitsAppliedIn(ctx context.Context, runner *gitcommand.Runner, base string, branch string) []string {
	output, err := runner.Run(ctx, "cherry", base, branch)
	if err != nil {
		return nil
	}
	commits := []string{}
	for _, line := range strings.Split(output, "\n") {
		if commit, applied := strings.CutPrefix(strings.TrimSpace(line), "- "); applied {
			commits = append(commits, commit)
		}
	}
	return commits
}

// firstLineOf returns the first line git prints, empty when it fails.
func firstLineOf(ctx context.Context, runner *gitcommand.Runner, arguments ...string) string {
	output, err := runner.Run(ctx, arguments...)
	if err != nil {
		return ""
	}
	line, _, _ := strings.Cut(output, "\n")
	return strings.TrimSpace(line)
}
