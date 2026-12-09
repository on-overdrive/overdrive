package diffs

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

// maximumReviewedFileSize keeps huge files out of the review editor.
const maximumReviewedFileSize = 2 * 1024 * 1024

// TextVersions is a changed file as it was where the worktree left the base
// and as it is in the worktree. A side is empty when the file does not exist
// there.
type TextVersions struct {
	Base    string `json:"base"`
	Current string `json:"current"`
	// Unreadable is set for a binary or too large file, whose text is left out.
	Unreadable bool `json:"unreadable"`
}

// ReadTextVersionsAgainstBase returns the text of a changed file where the
// worktree left the base and in the worktree, to review and edit it. The
// previous path is the one before a rename, or empty.
func ReadTextVersionsAgainstBase(ctx context.Context, worktreePath string, baseRevision string, path string, previousPath string) (TextVersions, error) {
	if previousPath == "" {
		previousPath = path
	}
	runner := gitcommand.NewRunner(worktreePath)
	mergeBase, err := runner.Run(ctx, "merge-base", baseRevision, "HEAD")
	if err != nil {
		return TextVersions{}, failures.Wrap(failures.KindGitFailed, "could not find where the branch left "+baseRevision, err)
	}
	base, baseReadable := readRevisionText(ctx, runner, strings.TrimSpace(mergeBase)+":"+previousPath)
	current, currentReadable, err := readWorktreeText(worktreePath, path)
	if err != nil {
		return TextVersions{}, err
	}
	if !baseReadable || !currentReadable {
		return TextVersions{Unreadable: true}, nil
	}
	return TextVersions{Base: base, Current: current}, nil
}

// readRevisionText returns a file of a revision, empty when it is not there,
// and whether it is text small enough to review.
func readRevisionText(ctx context.Context, runner *gitcommand.Runner, object string) (string, bool) {
	output, err := runner.Run(ctx, "cat-file", "-s", object)
	if err != nil {
		return "", true
	}
	size, err := strconv.Atoi(strings.TrimSpace(output))
	if err != nil || size > maximumReviewedFileSize {
		return "", false
	}
	content, err := runner.Run(ctx, "cat-file", "blob", object)
	if err != nil {
		return "", true
	}
	return content, isText([]byte(content))
}

// readWorktreeText returns a file of the worktree, empty when it is not
// there, and whether it is text small enough to review.
func readWorktreeText(worktreePath string, path string) (string, bool, error) {
	location := filepath.Join(worktreePath, path)
	information, err := os.Stat(location)
	if errors.Is(err, fs.ErrNotExist) {
		return "", true, nil
	}
	if err != nil {
		return "", false, failures.Wrap(failures.KindNotFound, "could not read "+path, err)
	}
	if information.IsDir() || information.Size() > maximumReviewedFileSize {
		return "", false, nil
	}
	content, err := os.ReadFile(location)
	if err != nil {
		return "", false, failures.Wrap(failures.KindNotFound, "could not read "+path, err)
	}
	return string(content), isText(content), nil
}

func isText(content []byte) bool {
	return bytes.IndexByte(content[:min(len(content), binaryProbeSize)], 0) < 0
}
