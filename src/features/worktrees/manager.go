package worktrees

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

const (
	worktreesDirectorySuffix = ".worktrees"
)

// Manager creates and removes worktrees. The tasks feature drives it.
type Manager struct{}

// NewManager returns a worktree manager.
func NewManager() *Manager {
	return &Manager{}
}

// Create adds a worktree for a new task and copies the shared files into it.
func (manager *Manager) Create(ctx context.Context, request CreateRequest) (Worktree, error) {
	runner := gitcommand.NewRunner(request.RepositoryPath)

	parentDirectory := worktreesDirectory(request.RepositoryPath, request.Directory)
	// Where an agent may have left links, git makes it in the sandbox.
	if !gitcommand.Exposed(parentDirectory) {
		if err := os.MkdirAll(parentDirectory, 0o755); err != nil {
			return Worktree{}, fmt.Errorf("creating the worktrees directory: %w", err)
		}
	}

	slug := Slugify(request.Title)
	worktreePath := filepath.Join(parentDirectory, uniqueName(slug, func(candidate string) bool {
		path := filepath.Join(parentDirectory, candidate)
		_, err := os.Stat(path)
		return err == nil || samePath(path, request.TakenPaths...)
	}))

	worktree, err := manager.addWorktree(ctx, runner, request, slug, worktreePath)
	if err != nil {
		return Worktree{}, err
	}

	if err := copySharedFiles(request.RepositoryPath, worktree.Path, request.SharedFiles); err != nil {
		return worktree, err
	}
	return worktree, nil
}

func (manager *Manager) addWorktree(ctx context.Context, runner *gitcommand.Runner, request CreateRequest, slug string, worktreePath string) (Worktree, error) {
	if request.StartPoint.Kind == StartPointKindExistingBranch {
		return addExistingBranch(ctx, runner, strings.TrimSpace(request.StartPoint.Value), worktreePath)
	}

	revision, err := resolveStartPoint(ctx, runner, request)
	if err != nil {
		return Worktree{}, err
	}

	branchName := strings.TrimSpace(request.BranchName)
	if branchName == "" {
		branchName = slug
	}
	branchName = uniqueName(branchName, func(candidate string) bool {
		return localBranchExists(ctx, runner, candidate)
	})

	if err := checkOut(ctx, runner, checkout{path: worktreePath, branch: branchName, startPoint: revision}); err != nil {
		return Worktree{}, gitFailure("could not create the worktree", err)
	}
	return Worktree{Path: worktreePath, Branch: branchName, StartPoint: revision}, nil
}

// addExistingBranch checks out a branch in a new worktree. A remote branch,
// such as origin/feature, gets a local branch tracking it, unless one of its
// name exists already.
func addExistingBranch(ctx context.Context, runner *gitcommand.Runner, branch string, worktreePath string) (Worktree, error) {
	// A worktree whose folder is gone still holds its branch until pruned.
	_, _ = runner.Run(ctx, "worktree", "prune")
	if localBranchExists(ctx, runner, branch) {
		if err := checkOut(ctx, runner, checkout{path: worktreePath, branch: branch}); err != nil {
			return Worktree{}, explainCheckout(branch, err)
		}
		return Worktree{Path: worktreePath, Branch: branch, StartPoint: branch}, nil
	}
	if !remoteBranchExists(ctx, runner, branch) {
		return Worktree{}, failures.New(failures.KindInvalidInput, "branch "+branch+" does not exist")
	}
	// origin/feature/login becomes feature/login.
	local := branch[strings.Index(branch, "/")+1:]
	wanted := checkout{path: worktreePath, branch: local, startPoint: branch, follows: true}
	if localBranchExists(ctx, runner, local) {
		wanted = checkout{path: worktreePath, branch: local}
	}
	if err := checkOut(ctx, runner, wanted); err != nil {
		return Worktree{}, explainCheckout(local, err)
	}
	return Worktree{Path: worktreePath, Branch: local, StartPoint: branch}, nil
}

// explainCheckout tells a branch checked out elsewhere from other failures.
func explainCheckout(branch string, err error) error {
	if strings.Contains(err.Error(), "already") && strings.Contains(err.Error(), "checked out") ||
		strings.Contains(err.Error(), "is already used by worktree") {
		return failures.Wrap(failures.KindConflict, branch+" is already checked out in another worktree", err)
	}
	return gitFailure("could not check out "+branch+" in a new worktree", err)
}

// samePath reports whether path names one of others, whatever their
// separators and, as on Windows, their case.
func samePath(path string, others ...string) bool {
	for _, other := range others {
		if other != "" && strings.EqualFold(filepath.Clean(filepath.FromSlash(path)), filepath.Clean(filepath.FromSlash(other))) {
			return true
		}
	}
	return false
}

// gitFailure adds to the message what git said, so the cause shows.
func gitFailure(message string, err error) error {
	return gitFailureOfKind(failures.KindGitFailed, message, err)
}

func gitFailureOfKind(kind failures.Kind, message string, err error) error {
	var unavailable *gitcommand.SandboxError
	if errors.As(err, &unavailable) {
		return failures.Wrap(failures.KindSandboxUnavailable, message+": "+unavailable.Error(), err)
	}
	var commandError *gitcommand.CommandError
	if errors.As(err, &commandError) {
		if reason := commandError.Reason(); reason != "" {
			message += ": " + reason
		}
	}
	return failures.Wrap(kind, message, err)
}

func remoteBranchExists(ctx context.Context, runner *gitcommand.Runner, branch string) bool {
	if !strings.Contains(branch, "/") {
		return false
	}
	_, err := runner.Run(ctx, "show-ref", "--verify", "--quiet", "refs/remotes/"+branch)
	return err == nil
}

// Missing reports whether a worktree lost its checkout, as when another tool
// removed it: its folder is gone or holds no .git entry.
func (manager *Manager) Missing(worktreePath string) bool {
	if worktreePath == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(worktreePath, ".git"))
	return errors.Is(err, os.ErrNotExist)
}

// RestoreRequest describes a missing worktree to check out again.
type RestoreRequest struct {
	RepositoryPath string
	WorktreePath   string
	Branch         string
	// StartPoint is where the branch came from, such as origin/feature, to
	// create it again when it is gone too.
	StartPoint  string
	SharedFiles []string
}

// Restore checks the branch out again at the path of a missing worktree. git
// accepts the empty folder a removal leaves behind while a terminal sits in it.
func (manager *Manager) Restore(ctx context.Context, request RestoreRequest) error {
	if !manager.Missing(request.WorktreePath) {
		return nil
	}
	runner := gitcommand.NewRunner(request.RepositoryPath)
	_, _ = runner.Run(ctx, "worktree", "prune")

	wanted := checkout{path: request.WorktreePath, branch: request.Branch}
	if !localBranchExists(ctx, runner, request.Branch) {
		if !remoteBranchExists(ctx, runner, request.StartPoint) {
			return failures.New(failures.KindNotFound, "branch "+request.Branch+" no longer exists")
		}
		wanted = checkout{path: request.WorktreePath, branch: request.Branch, startPoint: request.StartPoint, follows: true}
	}
	if err := checkOut(ctx, runner, wanted); err != nil {
		return gitFailure("could not recreate the worktree", err)
	}
	return copySharedFiles(request.RepositoryPath, request.WorktreePath, request.SharedFiles)
}

// RemoveRequest describes the worktree of a task to remove.
type RemoveRequest struct {
	RepositoryPath string
	WorktreePath   string
	Branch         string
	BaseBranch     string
	DeleteBranch   bool
	// Force removes a worktree with uncommitted changes and deletes a branch
	// with commits missing from the base branch.
	Force bool
	// SharedFiles were copied into the worktree at its creation; they do not
	// count as uncommitted changes.
	SharedFiles []string
}

// Remove deletes the worktree and, when asked, its branch. Without force it
// refuses to lose uncommitted changes or unmerged commits.
func (manager *Manager) Remove(ctx context.Context, request RemoveRequest) error {
	runner := gitcommand.NewRunner(request.RepositoryPath)

	if request.DeleteBranch && !request.Force && request.Branch != "" {
		unmerged, err := countLostCommits(ctx, runner, request.BaseBranch, request.Branch)
		if err == nil && unmerged > 0 {
			return failures.New(failures.KindUnmergedBranch,
				fmt.Sprintf("branch %s has %d commit(s) neither in %s nor on a remote", request.Branch, unmerged, request.BaseBranch))
		}
	}

	force := request.Force
	if _, err := os.Stat(request.WorktreePath); err == nil && !manager.Missing(request.WorktreePath) {
		arguments := []string{"worktree", "remove", request.WorktreePath}
		if request.Force || onlySharedFilesChanged(ctx, request.WorktreePath, request.SharedFiles) {
			arguments = []string{"worktree", "remove", "--force", request.WorktreePath}
		}
		if _, err := changing(runner, request.WorktreePath).Run(ctx, arguments...); err != nil && !manager.Missing(request.WorktreePath) {
			return gitFailureOfKind(failures.KindConflict, "could not remove the worktree", err)
		}
		// Git checked that nothing would be lost: what a program kept it from
		// removing can go as well.
		force = true
	}
	// Git leaves the folder when a process still works in it, as Windows
	// forbids removing it then; another tool may also have left it.
	if err := removeLeftover(request.WorktreePath, force); err != nil {
		return leftoverFailure(request.WorktreePath, err)
	}
	_, _ = runner.Run(ctx, "worktree", "prune")

	if request.DeleteBranch && request.Branch != "" && localBranchExists(ctx, runner, request.Branch) {
		if _, err := runner.Run(ctx, "branch", "-D", request.Branch); err != nil {
			return failures.Wrap(failures.KindGitFailed, "could not delete branch "+request.Branch, err)
		}
	}
	return nil
}

// ExcludeFromGit adds a pattern to the exclude file shared by every worktree
// of the repository, so files overdrive writes are never committed.
func (manager *Manager) ExcludeFromGit(ctx context.Context, repositoryPath string, pattern string) error {
	output, err := gitcommand.NewRunner(repositoryPath).Run(ctx, "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return fmt.Errorf("locating the git directory: %w", err)
	}
	shared := strings.TrimSpace(output)
	if gitcommand.Protected(repositoryPath) {
		return excludeUnlinked(shared, pattern)
	}
	excludePath := filepath.Join(shared, "info", "exclude")

	content, err := os.ReadFile(excludePath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("reading %s: %w", excludePath, err)
	}
	for _, line := range strings.Split(string(content), "\n") {
		if strings.TrimSpace(line) == pattern {
			return nil
		}
	}

	if err := os.MkdirAll(filepath.Dir(excludePath), 0o755); err != nil {
		return err
	}
	file, err := os.OpenFile(excludePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("opening %s: %w", excludePath, err)
	}
	prefix := ""
	if len(content) > 0 && !strings.HasSuffix(string(content), "\n") {
		prefix = "\n"
	}
	_, err = file.WriteString(prefix + pattern + "\n")
	return errors.Join(err, file.Close())
}

// List returns the worktrees of a repository.
func (manager *Manager) List(ctx context.Context, repositoryPath string) ([]ListedWorktree, error) {
	output, err := gitcommand.NewRunner(repositoryPath).Run(ctx, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, failures.Wrap(failures.KindGitFailed, "could not list the worktrees", err)
	}
	return parseWorktreeList(output), nil
}

// CheckedOutAt returns the worktree of a repository where a local branch is
// checked out, empty when none is.
func (manager *Manager) CheckedOutAt(ctx context.Context, repositoryPath string, branch string) (string, error) {
	listed, err := manager.List(ctx, repositoryPath)
	if err != nil {
		return "", err
	}
	for _, worktree := range listed {
		if worktree.Branch == branch && !worktree.Prunable && !worktree.Bare {
			return filepath.FromSlash(worktree.Path), nil
		}
	}
	return "", nil
}

// Branches returns the local and remote branches of a repository.
func (manager *Manager) Branches(ctx context.Context, repositoryPath string) ([]Branch, error) {
	output, err := gitcommand.NewRunner(repositoryPath).Run(ctx,
		"for-each-ref", "--sort=-committerdate", "--format=%(refname)", "refs/heads", "refs/remotes")
	if err != nil {
		return nil, failures.Wrap(failures.KindGitFailed, "could not list the branches", err)
	}

	branches := []Branch{}
	for _, reference := range strings.Fields(output) {
		switch {
		case strings.HasPrefix(reference, "refs/heads/"):
			branches = append(branches, Branch{Name: strings.TrimPrefix(reference, "refs/heads/")})
		case strings.HasPrefix(reference, "refs/remotes/") && !strings.HasSuffix(reference, "/HEAD"):
			branches = append(branches, Branch{Name: strings.TrimPrefix(reference, "refs/remotes/"), Remote: true})
		}
	}
	return branches, nil
}

// onlySharedFilesChanged reports whether the only differences of the
// worktree are the shared files overdrive copied into it.
func onlySharedFilesChanged(ctx context.Context, worktreePath string, sharedFiles []string) bool {
	output, err := gitcommand.NewRunner(worktreePath).Run(ctx, "-c", "core.quotePath=false", "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return false
	}
	for _, entry := range strings.Split(output, "\x00") {
		if len(entry) < 4 {
			continue
		}
		if entry[:2] != "??" || !isSharedFile(entry[3:], sharedFiles) {
			return false
		}
	}
	return true
}

func isSharedFile(path string, sharedFiles []string) bool {
	for _, shared := range sharedFiles {
		cleaned := filepath.ToSlash(filepath.Clean(shared))
		if path == cleaned || strings.HasPrefix(path, cleaned+"/") {
			return true
		}
	}
	return false
}

func worktreesDirectory(repositoryPath string, configured string) string {
	if configured == "" {
		return filepath.Join(filepath.Dir(repositoryPath), filepath.Base(repositoryPath)+worktreesDirectorySuffix)
	}
	if filepath.IsAbs(configured) {
		return configured
	}
	return filepath.Join(repositoryPath, configured)
}

func resolveStartPoint(ctx context.Context, runner *gitcommand.Runner, request CreateRequest) (string, error) {
	candidates := []string{strings.TrimSpace(request.StartPoint.Value)}
	if request.StartPoint.Kind == StartPointKindBase || candidates[0] == "" {
		candidates = []string{request.BaseBranch, "origin/" + request.BaseBranch}
	}
	for _, candidate := range candidates {
		if candidate != "" && revisionExists(ctx, runner, candidate) {
			return candidate, nil
		}
	}
	return "", failures.New(failures.KindInvalidInput, "start point "+candidates[0]+" does not exist")
}

func revisionExists(ctx context.Context, runner *gitcommand.Runner, revision string) bool {
	_, err := runner.Run(ctx, "rev-parse", "--verify", "--quiet", revision+"^{commit}")
	return err == nil
}

func localBranchExists(ctx context.Context, runner *gitcommand.Runner, branch string) bool {
	_, err := runner.Run(ctx, "show-ref", "--verify", "--quiet", "refs/heads/"+branch)
	return err == nil
}

// countCommits counts the commits git rev-list selects with the arguments.
func countCommits(ctx context.Context, runner *gitcommand.Runner, arguments ...string) (int, error) {
	output, err := runner.Run(ctx, append([]string{"rev-list", "--count"}, arguments...)...)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(output))
}
