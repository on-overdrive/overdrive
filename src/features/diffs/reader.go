package diffs

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

const (
	// maximumUntrackedFileSize keeps huge generated files out of the diff.
	maximumUntrackedFileSize = 512 * 1024
	binaryProbeSize          = 8000
)

// diffArguments make git output stable, unquoted paths and detected renames.
var diffArguments = []string{"-c", "core.quotePath=false", "diff", "--no-color", "--no-ext-diff", "--find-renames", "--unified=3"}

// AgainstBase returns every change of the worktree since it left the base:
// commits, staged and unstaged changes, and untracked files.
func AgainstBase(ctx context.Context, worktreePath string, baseRevision string) ([]domain.FileChange, error) {
	runner := gitcommand.NewRunner(worktreePath)
	mergeBase, err := mergeBaseWith(ctx, runner, baseRevision)
	if err != nil {
		return nil, err
	}
	output, err := runner.Run(ctx, append(diffArguments, mergeBase)...)
	if err != nil {
		return nil, failures.Wrap(failures.KindGitFailed, "could not read the diff", err)
	}
	return withUntracked(ctx, runner, ParseUnifiedDiff(output))
}

// DiffersFromBase reports whether AgainstBase has something to show, without
// reading the changes.
func DiffersFromBase(ctx context.Context, worktreePath string, baseRevision string) (bool, error) {
	runner := gitcommand.NewRunner(worktreePath)
	mergeBase, err := mergeBaseWith(ctx, runner, baseRevision)
	if err != nil {
		return false, err
	}
	output, err := runner.Run(ctx, "diff", "--no-ext-diff", "--name-only", mergeBase)
	if err != nil {
		return false, failures.Wrap(failures.KindGitFailed, "could not read the diff", err)
	}
	if output != "" {
		return true, nil
	}
	untracked, err := runner.Run(ctx, "ls-files", "--others", "--exclude-standard")
	return untracked != "", err
}

func mergeBaseWith(ctx context.Context, runner *gitcommand.Runner, baseRevision string) (string, error) {
	mergeBase, err := runner.Run(ctx, "merge-base", baseRevision, "HEAD")
	if err != nil {
		return "", failures.Wrap(failures.KindGitFailed, "could not find where the branch left "+baseRevision, err)
	}
	return strings.TrimSpace(mergeBase), nil
}

// Unstaged returns the changes of the worktree not yet in the index,
// untracked files included.
func Unstaged(ctx context.Context, worktreePath string) ([]domain.FileChange, error) {
	runner := gitcommand.NewRunner(worktreePath)
	output, err := runner.Run(ctx, diffArguments...)
	if err != nil {
		return nil, failures.Wrap(failures.KindGitFailed, "could not read the unstaged changes", err)
	}
	return withUntracked(ctx, runner, ParseUnifiedDiff(output))
}

// Staged returns the changes in the index, ready to commit.
func Staged(ctx context.Context, worktreePath string) ([]domain.FileChange, error) {
	output, err := gitcommand.NewRunner(worktreePath).Run(ctx, append(diffArguments, "--cached")...)
	if err != nil {
		return nil, failures.Wrap(failures.KindGitFailed, "could not read the staged changes", err)
	}
	return ParseUnifiedDiff(output), nil
}

func withUntracked(ctx context.Context, runner *gitcommand.Runner, changes []domain.FileChange) ([]domain.FileChange, error) {
	output, err := runner.Run(ctx, "-c", "core.quotePath=false", "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return changes, nil
	}
	for _, path := range strings.Split(output, "\x00") {
		if path == "" {
			continue
		}
		changes = append(changes, untrackedChange(runner.WorkingDirectory(), path))
	}
	if changes == nil {
		changes = []domain.FileChange{}
	}
	return changes, nil
}

// untrackedChange shows a new file as one hunk adding all its lines.
func untrackedChange(worktreePath string, path string) domain.FileChange {
	change := domain.FileChange{Path: path, Status: domain.FileChangeStatusUntracked, Hunks: []domain.Hunk{}}
	information, err := os.Stat(filepath.Join(worktreePath, path))
	if err != nil || information.IsDir() || information.Size() > maximumUntrackedFileSize {
		change.Binary = err == nil && !information.IsDir()
		return change
	}
	content, err := os.ReadFile(filepath.Join(worktreePath, path))
	if err != nil {
		return change
	}
	if bytes.IndexByte(content[:min(len(content), binaryProbeSize)], 0) >= 0 {
		change.Binary = true
		return change
	}
	if len(content) == 0 {
		return change
	}

	text := string(content)
	endsWithNewline := strings.HasSuffix(text, "\n")
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	hunk := domain.Hunk{Header: "@@ -0,0 +1," + strconv.Itoa(len(lines)) + " @@", NewStart: 1, NewLines: len(lines), Lines: make([]domain.DiffLine, len(lines))}
	for index, line := range lines {
		hunk.Lines[index] = domain.DiffLine{Kind: domain.DiffLineKindAddition, Content: line, NewNumber: index + 1}
	}
	if !endsWithNewline {
		hunk.Lines[len(lines)-1].NoNewlineAtEndNew = true
	}
	change.Hunks = []domain.Hunk{hunk}
	change.CountLines()
	return change
}

// commitPattern accepts an abbreviated or full commit hash, and nothing git
// could read as an option.
var commitPattern = regexp.MustCompile(`^[0-9a-f]{4,64}$`)

// OfCommit returns the changes a commit made to a file, against its first
// parent, or against nothing for the first commit. A renamed file gives its
// previous path, so git pairs both.
func OfCommit(ctx context.Context, worktreePath string, hash string, path string, previousPath string) ([]domain.FileChange, error) {
	if !commitPattern.MatchString(hash) {
		return nil, failures.New(failures.KindInvalidInput, hash+" is not a commit")
	}
	paths := []string{path}
	if previousPath != "" && previousPath != path {
		paths = append(paths, previousPath)
	}
	arguments := []string{"-c", "core.quotePath=false", "show", "--format=", "--diff-merges=first-parent", "--no-color", "--no-ext-diff", "--find-renames", "--unified=3", hash, "--"}
	output, err := gitcommand.NewRunner(worktreePath).Run(ctx, append(arguments, paths...)...)
	if err != nil {
		return nil, failures.Wrap(failures.KindGitFailed, "could not read the changes of "+hash, err)
	}
	return ParseUnifiedDiff(output), nil
}
