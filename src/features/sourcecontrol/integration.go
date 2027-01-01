package sourcecontrol

import (
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

// Merge merges a commit into the branch of the worktree. Name, when given,
// names the branch to merge, so the merge commit tells it; otherwise the
// commit is merged by its hash. Uncommitted changes are set aside meanwhile.
// A merge stopped by conflicts, or by a hook, is undone, leaving the branch as
// it was.
func (service *Service) Merge(request CommitActionRequest) error {
	target, err := integrationTarget(request)
	if err != nil {
		return err
	}
	joining := newIntegration(request.WorktreePath, request.WithoutHooks)
	return joining.run("the merge met conflicts and was undone; merge in a terminal to resolve them",
		"merge", "--no-edit", "--autostash", target)
}

// Rebase replays the commits of the branch of the worktree on top of a
// commit, or of the branch Name names. Uncommitted changes are set aside
// meanwhile. A rebase stopped by conflicts, or by a hook, is undone, leaving
// the branch as it was.
func (service *Service) Rebase(request CommitActionRequest) error {
	target, err := integrationTarget(request)
	if err != nil {
		return err
	}
	joining := newIntegration(request.WorktreePath, request.WithoutHooks)
	return joining.run(rebaseConflicts, "rebase", "--autostash", target)
}

const rebaseConflicts = "the rebase met conflicts and was undone; rebase in a terminal to resolve them"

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

// runnerOf runs the commands of a worktree, without any hook when the user
// chose so.
func runnerOf(worktreePath string, withoutHooks bool) *gitcommand.Runner {
	runner := gitcommand.NewRunner(worktreePath)
	if withoutHooks {
		return runner.WithoutHooks()
	}
	return runner
}

// integration brings commits to the branch of a worktree, or leaves it as it
// was.
type integration struct {
	runner *gitcommand.Runner
	// undoing is what undoes it. Where an agent in a sandbox could have written
	// the hooks, none may stop that.
	undoing *gitcommand.Runner
	// head is the commit of the branch, and staged the tree of the index when it
	// has changes: git gives those back as not staged. Both are empty where no
	// hook is told of.
	head   string
	staged string
}

func newIntegration(worktreePath string, withoutHooks bool) integration {
	runner := runnerOf(worktreePath, withoutHooks)
	started := integration{runner: runner, undoing: runner}
	if !gitcommand.Protected(worktreePath) {
		return started
	}
	started.undoing = runner.WithoutHooks()
	started.head = started.read("rev-parse", "--verify", "HEAD")
	if started.read("diff", "--cached", "--name-only") != "" {
		started.staged = started.read("write-tree")
	}
	return started
}

func (started integration) read(arguments ...string) string {
	output, err := runWith(started.undoing, arguments...)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(output)
}

// run merges or rebases onto the last argument, and undoes what it started when
// that fails.
func (started integration) run(conflicts string, arguments ...string) error {
	command, target := arguments[0], arguments[len(arguments)-1]
	output, err := runWith(started.runner, arguments...)
	if err == nil {
		return nil
	}
	worktreePath := started.runner.WorkingDirectory()
	underWay := command == "merge" && mergeInProgress(worktreePath) || command == "rebase" && rebaseInProgress(worktreePath)
	switch {
	case underWay:
		_, _ = runWith(started.undoing, command, "--abort")
	case command == "merge" && failures.Is(err, failures.KindHookFailed) && started.read("rev-parse", "--verify", "HEAD") == started.head:
		// A hook may refuse the move of the branch once its files were written.
		_, _ = runWith(started.undoing, "read-tree", "-m", "-u", target, started.head)
	}
	if started.staged != "" {
		_, _ = runWith(started.undoing, "read-tree", started.staged)
	}
	if underWay && !saysWhy(err) {
		return failures.New(failures.KindConflict, conflicts)
	}
	return explain(output, err)
}

func mergeInProgress(worktreePath string) bool {
	_, err := run(worktreePath, "rev-parse", "--verify", "--quiet", "MERGE_HEAD")
	return err == nil
}
