package sourcecontrol

import (
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Merge merges a commit into the branch of the worktree. Name, when given,
// names the branch to merge, so the merge commit tells it; otherwise the
// commit is merged by its hash. Uncommitted changes are set aside meanwhile.
// A merge stopped by conflicts is undone, leaving the branch as it was.
func (service *Service) Merge(request CommitActionRequest) error {
	target, err := integrationTarget(request)
	if err != nil {
		return err
	}
	output, err := run(request.WorktreePath, "merge", "--no-edit", "--autostash", target)
	if err != nil && mergeInProgress(request.WorktreePath) {
		_, _ = run(request.WorktreePath, "merge", "--abort")
		if saysWhy(err) {
			return err
		}
		return failures.New(failures.KindConflict, "the merge met conflicts and was undone; merge in a terminal to resolve them")
	}
	return explain(output, err)
}

// Rebase replays the commits of the branch of the worktree on top of a
// commit, or of the branch Name names. Uncommitted changes are set aside
// meanwhile. A rebase stopped by conflicts is undone, leaving the branch as
// it was.
func (service *Service) Rebase(request CommitActionRequest) error {
	target, err := integrationTarget(request)
	if err != nil {
		return err
	}
	output, err := run(request.WorktreePath, "rebase", "--autostash", target)
	if err != nil && rebaseInProgress(request.WorktreePath) {
		_, _ = run(request.WorktreePath, "rebase", "--abort")
		if saysWhy(err) {
			return err
		}
		return failures.New(failures.KindConflict, "the rebase met conflicts and was undone; rebase in a terminal to resolve them")
	}
	return explain(output, err)
}

// integrationTarget is the branch the request names, when it names one that
// exists, otherwise its commit.
func integrationTarget(request CommitActionRequest) (string, error) {
	name := strings.TrimSpace(request.Name)
	if name == "" {
		return request.Hash, checkRevision(request.Hash)
	}
	if strings.HasPrefix(name, "-") {
		return "", failures.New(failures.KindInvalidInput, "“"+name+"” is not a branch")
	}
	if _, err := run(request.WorktreePath, "rev-parse", "--verify", "--quiet", "--end-of-options", name+"^{commit}"); err != nil {
		return "", failures.New(failures.KindNotFound, "“"+name+"” is not a branch")
	}
	return name, nil
}

func mergeInProgress(worktreePath string) bool {
	_, err := run(worktreePath, "rev-parse", "--verify", "--quiet", "MERGE_HEAD")
	return err == nil
}
