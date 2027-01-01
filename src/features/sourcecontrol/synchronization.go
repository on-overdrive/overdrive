package sourcecontrol

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

const (
	fetchIntervalSettingKey = "sourceControl.fetchIntervalMinutes"
	// DefaultFetchIntervalMinutes is how often remotes are fetched until the
	// user chooses otherwise.
	DefaultFetchIntervalMinutes = 5
	// maximumFetchIntervalMinutes keeps the setting to a day.
	maximumFetchIntervalMinutes = 24 * 60
	// networkTimeout stops a fetch or a pull stuck on an unreachable remote.
	networkTimeout = 2 * time.Minute
	// upstreamRevision is the branch the one checked out follows. What a
	// protected pull does takes two commands: one reaches the remote, and the
	// other writes the files in a sandbox.
	upstreamRevision = "@{upstream}"
)

// Fetch updates the remote branches of the repository of a worktree, and
// forgets the deleted ones. A repository without remote has nothing to fetch.
func (service *Service) Fetch(worktreePath string) error {
	if remotes, err := run(worktreePath, "remote"); err != nil || strings.TrimSpace(remotes) == "" {
		return err
	}
	return runOnNetwork(worktreePath, "the fetch failed", "fetch", "--prune", "--quiet")
}

// Pull brings the commits of the upstream into the branch by fast-forward;
// a branch that diverged from its upstream is refused, to be rebased with
// PullRebase.
func (service *Service) Pull(worktreePath string) error {
	return service.pull(worktreePath, false)
}

// PullWithoutHooks pulls as Pull does, without any hook: only the user may
// choose it.
func (service *Service) PullWithoutHooks(worktreePath string) error {
	return service.pull(worktreePath, true)
}

func (service *Service) pull(worktreePath string, withoutHooks bool) error {
	status, err := service.pullableStatus(worktreePath)
	if err != nil {
		return err
	}
	if status.Ahead > 0 && status.Behind > 0 {
		return failures.New(failures.KindConflict, "the branch and "+status.Upstream+" have diverged")
	}
	if gitcommand.Protected(worktreePath) {
		if err := runOnNetwork(worktreePath, "the pull failed", "fetch", "--quiet"); err != nil {
			return err
		}
		return newIntegration(worktreePath, withoutHooks).run("", "merge", "--ff-only", upstreamRevision)
	}
	return runOnNetworkWith(runnerOf(worktreePath, withoutHooks), "the pull failed", "pull", "--ff-only", "--no-rebase")
}

// PullRebase replays the commits of the branch on top of its upstream,
// setting uncommitted changes aside meanwhile. A rebase stopped by conflicts,
// or by a hook, is undone, leaving the branch as it was.
func (service *Service) PullRebase(worktreePath string) error {
	return service.pullRebase(worktreePath, false)
}

// PullRebaseWithoutHooks rebases as PullRebase does, without any hook: only the
// user may choose it.
func (service *Service) PullRebaseWithoutHooks(worktreePath string) error {
	return service.pullRebase(worktreePath, true)
}

func (service *Service) pullRebase(worktreePath string, withoutHooks bool) error {
	if _, err := service.pullableStatus(worktreePath); err != nil {
		return err
	}
	if gitcommand.Protected(worktreePath) {
		if err := runOnNetwork(worktreePath, "the rebase failed", "fetch", "--quiet"); err != nil {
			return err
		}
		return newIntegration(worktreePath, withoutHooks).run(rebaseConflicts, "rebase", "--autostash", "--fork-point", upstreamRevision)
	}
	err := runOnNetworkWith(runnerOf(worktreePath, withoutHooks), "the rebase failed", "pull", "--rebase", "--autostash")
	if err != nil && rebaseInProgress(worktreePath) {
		_, _ = run(worktreePath, "rebase", "--abort")
		return failures.New(failures.KindConflict, rebaseConflicts)
	}
	return err
}

// FetchInterval returns how many minutes pass between two fetches of the
// remotes; zero means never.
func (service *Service) FetchInterval() int {
	value, found, err := service.settings.Get(fetchIntervalSettingKey)
	if err != nil || !found {
		return DefaultFetchIntervalMinutes
	}
	minutes, err := strconv.Atoi(value)
	if err != nil || minutes < 0 {
		return DefaultFetchIntervalMinutes
	}
	return minutes
}

// SetFetchInterval sets how many minutes pass between two fetches; zero
// turns the periodic fetch off.
func (service *Service) SetFetchInterval(minutes int) error {
	if minutes < 0 || minutes > maximumFetchIntervalMinutes {
		return failures.New(failures.KindInvalidInput, "choose an interval between 0 and 1440 minutes")
	}
	return service.settings.Set(fetchIntervalSettingKey, strconv.Itoa(minutes))
}

func (service *Service) pullableStatus(worktreePath string) (Status, error) {
	status, err := service.Status(worktreePath)
	if err != nil {
		return status, err
	}
	if status.Branch == "" {
		return status, failures.New(failures.KindConflict, "a detached HEAD cannot be pulled")
	}
	if status.Upstream == "" || status.UpstreamGone {
		return status, failures.New(failures.KindConflict, "the branch has no upstream to pull from")
	}
	return status, nil
}

func rebaseInProgress(worktreePath string) bool {
	for _, directory := range []string{"rebase-merge", "rebase-apply"} {
		path, err := run(worktreePath, "rev-parse", "--git-path", directory)
		if err != nil {
			continue
		}
		path = strings.TrimSpace(path)
		if !filepath.IsAbs(path) {
			path = filepath.Join(worktreePath, path)
		}
		if _, err := os.Stat(path); err == nil {
			return true
		}
	}
	return false
}

// runOnNetwork runs a git command that reaches a remote, within a timeout,
// and reports what git said when it fails.
func runOnNetwork(worktreePath string, message string, arguments ...string) error {
	return runOnNetworkWith(gitcommand.NewRunner(worktreePath), message, arguments...)
}

func runOnNetworkWith(runner *gitcommand.Runner, message string, arguments ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), networkTimeout)
	defer cancel()
	_, err := runner.Run(ctx, arguments...)
	if err == nil {
		return nil
	}
	if failure := gitFailure(message, err); saysWhy(failure) {
		return failure
	}
	if ctx.Err() != nil {
		return failures.Wrap(failures.KindGitFailed, message+": the remote did not answer", err)
	}
	if explained := explain("", err); explained != err {
		return explained
	}
	return failures.Wrap(failures.KindGitFailed, message, err)
}
