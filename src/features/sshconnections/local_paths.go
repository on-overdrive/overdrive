package sshconnections

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// insideWorktree resolves a local path of a copy against the worktree of the
// task, and refuses one outside it, links included: an agent copies only
// what its task holds.
func insideWorktree(worktreePath string, path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", failures.New(failures.KindInvalidInput, "give a local path")
	}
	root, err := filepath.EvalSymlinks(worktreePath)
	if err != nil {
		return "", failures.Wrap(failures.KindNotFound, "the worktree of the task is missing", err)
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(worktreePath, path)
	}
	resolved, err := resolveExisting(filepath.Clean(path))
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(root, resolved)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", failures.New(failures.KindInvalidInput, path+" is outside the worktree of the task")
	}
	return resolved, nil
}

// resolveExisting follows the links of the longest part of the path that
// exists, and keeps the rest, which a download may create.
func resolveExisting(path string) (string, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err == nil {
		return resolved, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return "", failures.Wrap(failures.KindInvalidInput, "could not read "+path, err)
	}
	parent := filepath.Dir(path)
	if parent == path {
		return path, nil
	}
	resolvedParent, err := resolveExisting(parent)
	if err != nil {
		return "", err
	}
	return filepath.Join(resolvedParent, filepath.Base(path)), nil
}
