// Package sourcecontrol stages, discards, commits, pushes and pulls the
// changes of a worktree.
package sourcecontrol

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

const defaultRemote = "origin"

// Service lets the frontend change the index and history of a worktree.
type Service struct {
	settings SettingsStore
}

// NewService returns the source control service.
func NewService(settings SettingsStore) *Service {
	return &Service{settings: settings}
}

// HunkRequest names a hunk of a file of a worktree.
type HunkRequest struct {
	WorktreePath string      `json:"worktreePath"`
	Path         string      `json:"path"`
	Hunk         domain.Hunk `json:"hunk"`
}

// StageFiles adds whole files to the index, untracked files included.
func (service *Service) StageFiles(worktreePath string, paths []string) error {
	if len(paths) == 0 {
		return nil
	}
	_, err := run(worktreePath, append([]string{"add", "--all", "--"}, paths...)...)
	return err
}

// UnstageFiles removes whole files from the index, keeping their changes.
func (service *Service) UnstageFiles(worktreePath string, paths []string) error {
	if len(paths) == 0 {
		return nil
	}
	_, err := run(worktreePath, append([]string{"reset", "--quiet", "--"}, paths...)...)
	return err
}

// StageHunk adds one hunk of the unstaged changes to the index.
func (service *Service) StageHunk(request HunkRequest) error {
	return apply(request, "--cached")
}

// UnstageHunk removes one hunk of the staged changes from the index.
func (service *Service) UnstageHunk(request HunkRequest) error {
	return apply(request, "--cached", "--reverse")
}

// DiscardHunk throws away one hunk of the unstaged changes.
func (service *Service) DiscardHunk(request HunkRequest) error {
	return apply(request, "--reverse")
}

// DiscardFiles throws away the unstaged changes of files; untracked files
// are deleted.
func (service *Service) DiscardFiles(worktreePath string, paths []string) error {
	ctx := context.Background()
	runner := gitcommand.NewRunner(worktreePath)
	for _, path := range paths {
		if !isFileOfWorktree(path) {
			return failures.New(failures.KindInvalidInput, path+" is not a file of the worktree")
		}
		if _, err := runner.Run(ctx, "ls-files", "--error-unmatch", "--", path); err != nil {
			if err := removeInside(worktreePath, path); err != nil {
				return err
			}
			continue
		}
		if _, err := runner.Run(ctx, "checkout", "--", path); err != nil {
			return gitFailure("could not discard "+path, err)
		}
	}
	return nil
}

// Commit records the staged changes and returns the new commit hash. Where an
// agent in a sandbox could write, the hooks run in that sandbox: one that fails
// is a failure of its own kind, as is a sandbox that does not start.
func (service *Service) Commit(worktreePath string, message string) (string, error) {
	return commit(gitcommand.NewRunner(worktreePath), message)
}

// CommitWithoutHooks commits as Commit does, without any hook: only the user
// may choose it.
func (service *Service) CommitWithoutHooks(worktreePath string, message string) (string, error) {
	return commit(gitcommand.NewRunner(worktreePath).WithoutHooks(), message)
}

func commit(runner *gitcommand.Runner, message string) (string, error) {
	worktreePath := runner.WorkingDirectory()
	if strings.TrimSpace(message) == "" {
		return "", failures.New(failures.KindInvalidInput, "write a commit message")
	}
	if staged, _ := run(worktreePath, "diff", "--cached", "--name-only"); strings.TrimSpace(staged) == "" {
		return "", failures.New(failures.KindInvalidInput, "stage changes before committing")
	}
	if _, err := runner.RunWithInput(context.Background(), strings.NewReader(message), "commit", "--file", "-", "--cleanup=strip"); err != nil {
		return "", gitFailure("the commit failed", err)
	}
	hash, err := run(worktreePath, "rev-parse", "HEAD")
	return strings.TrimSpace(hash), err
}

// Push sends the branch to its upstream, setting origin as upstream on the
// first push. It never forces. Its hook runs as those of Commit do.
func (service *Service) Push(worktreePath string) error {
	return service.push(gitcommand.NewRunner(worktreePath))
}

// PushWithoutHooks pushes as Push does, without any hook: only the user may
// choose it.
func (service *Service) PushWithoutHooks(worktreePath string) error {
	return service.push(gitcommand.NewRunner(worktreePath).WithoutHooks())
}

func (service *Service) push(runner *gitcommand.Runner) error {
	worktreePath := runner.WorkingDirectory()
	status, err := service.Status(worktreePath)
	if err != nil {
		return err
	}
	if status.Branch == "" {
		return failures.New(failures.KindConflict, "a detached HEAD cannot be pushed")
	}
	if !status.CanPush {
		return failures.New(failures.KindConflict, "the repository has no "+defaultRemote+" remote to push to")
	}
	if status.Upstream != "" {
		_, err = runWith(runner, "push")
		return err
	}
	_, err = runWith(runner, "push", "--set-upstream", defaultRemote, status.Branch)
	return err
}

// Status describes the branch of a worktree.
type Status struct {
	Branch   string `json:"branch"`
	Upstream string `json:"upstream"`
	Ahead    int    `json:"ahead"`
	Behind   int    `json:"behind"`
	// UpstreamGone tells that the upstream branch was deleted on the remote.
	UpstreamGone bool `json:"upstreamGone"`
	// CanPush tells whether the branch has somewhere to go: an upstream, or
	// an origin remote to set as its upstream.
	CanPush bool `json:"canPush"`
}

// Status returns the branch, upstream and divergence of a worktree.
func (service *Service) Status(worktreePath string) (Status, error) {
	output, err := run(worktreePath, "status", "--porcelain=v2", "--branch", "--untracked-files=no")
	if err != nil {
		return Status{}, err
	}
	status := parseBranchStatus(output)
	status.CanPush = status.Branch != "" && (status.Upstream != "" || hasRemote(worktreePath, defaultRemote))
	return status, nil
}

func hasRemote(worktreePath string, remote string) bool {
	output, err := run(worktreePath, "remote")
	if err != nil {
		return false
	}
	for _, name := range strings.Fields(output) {
		if name == remote {
			return true
		}
	}
	return false
}

func parseBranchStatus(output string) Status {
	status := Status{}
	divergenceKnown := false
	for _, line := range strings.Split(output, "\n") {
		switch {
		case strings.HasPrefix(line, "# branch.head "):
			if head := strings.TrimPrefix(line, "# branch.head "); head != "(detached)" {
				status.Branch = head
			}
		case strings.HasPrefix(line, "# branch.upstream "):
			status.Upstream = strings.TrimPrefix(line, "# branch.upstream ")
		case strings.HasPrefix(line, "# branch.ab "):
			fields := strings.Fields(strings.TrimPrefix(line, "# branch.ab "))
			divergenceKnown = true
			if len(fields) == 2 {
				status.Ahead, _ = strconv.Atoi(strings.TrimPrefix(fields[0], "+"))
				status.Behind, _ = strconv.Atoi(strings.TrimPrefix(fields[1], "-"))
			}
		}
	}
	// git gives no divergence for an upstream that no longer exists.
	status.UpstreamGone = status.Upstream != "" && !divergenceKnown
	return status
}

func apply(request HunkRequest, options ...string) error {
	patch := request.Hunk.Patch(request.Path)
	arguments := append([]string{"apply", "--whitespace=nowarn"}, options...)
	arguments = append(arguments, "-")
	_, err := gitcommand.NewRunner(request.WorktreePath).RunWithInput(context.Background(), strings.NewReader(patch), arguments...)
	if err != nil {
		if failure := gitFailure("", err); saysWhy(failure) {
			return failure
		}
		return failures.Wrap(failures.KindConflict, "the file changed since the diff was read; refresh and try again", err)
	}
	return nil
}

func run(worktreePath string, arguments ...string) (string, error) {
	return runWith(gitcommand.NewRunner(worktreePath), arguments...)
}

func runWith(runner *gitcommand.Runner, arguments ...string) (string, error) {
	output, err := runner.Run(context.Background(), arguments...)
	if err != nil {
		return output, gitFailure("git "+arguments[0]+" failed", err)
	}
	return output, nil
}

// isFileOfWorktree reports whether a path names something inside the
// worktree, not the worktree itself: discarding "." would throw away every
// change, and deleting it the whole worktree.
func isFileOfWorktree(path string) bool {
	native := filepath.FromSlash(path)
	return filepath.IsLocal(native) && filepath.Clean(native) != "."
}

// removeInside deletes a file or folder of the worktree, never the worktree
// itself nor anything a symbolic link on the way leads to.
func removeInside(worktreePath string, path string) error {
	outside := failures.New(failures.KindInvalidInput, path+" is not a file of the worktree")
	if !isFileOfWorktree(path) {
		return outside
	}
	native := filepath.FromSlash(path)
	root, err := filepath.EvalSymlinks(worktreePath)
	if err != nil {
		return failures.Wrap(failures.KindNotFound, "the worktree folder does not exist", err)
	}
	target := filepath.Join(root, native)
	// The file itself goes as it is, a link included; the folders leading to
	// it must stay in the worktree.
	parent, err := filepath.EvalSymlinks(filepath.Dir(target))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return failures.Wrap(failures.KindGitFailed, "could not delete "+path, err)
	}
	if relative, err := filepath.Rel(root, parent); err != nil || !filepath.IsLocal(relative) {
		return outside
	}
	// The folder may become a link between the look above and the removal.
	folder, err := gitcommand.OpenFolder(parent, ".", false)
	if err == nil {
		err = errors.Join(folder.RemoveAll(filepath.Base(target)), folder.Close())
	}
	if err != nil {
		return failures.Wrap(failures.KindGitFailed, "could not delete "+path, err)
	}
	return nil
}
