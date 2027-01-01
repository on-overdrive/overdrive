// Package workspacepath keeps the paths of files inside the folder of a
// workspace.
package workspacepath

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Resolve returns the real path of a file of the folder. A path from the
// interface or a saved layout can be anything, so this guard keeps reads and
// writes in the workspace: absolute paths, "..", and symbolic links leaving
// it are refused.
func Resolve(folder string, path string) (string, error) {
	outside := failures.New(failures.KindInvalidInput, "the path is outside the workspace")
	native := filepath.FromSlash(path)
	if path == "" || filepath.IsAbs(native) || filepath.VolumeName(native) != "" || strings.HasPrefix(path, "/") || strings.HasPrefix(path, `\`) {
		return "", outside
	}
	root, err := filepath.EvalSymlinks(folder)
	if err != nil {
		return "", failures.Wrap(failures.KindNotFound, "the workspace folder does not exist", err)
	}
	target := filepath.Join(root, native)
	resolved, err := resolveExisting(target)
	if err != nil {
		return "", outside
	}
	relative, err := filepath.Rel(root, resolved)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", outside
	}
	return resolved, nil
}

// resolveExisting resolves the symbolic links of a path that may not exist
// yet: the missing end is kept as written under its nearest existing folder.
func resolveExisting(path string) (string, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if !errors.Is(err, fs.ErrNotExist) {
		return resolved, err
	}
	parent := filepath.Dir(path)
	if parent == path {
		return "", err
	}
	resolvedParent, err := resolveExisting(parent)
	if err != nil {
		return "", err
	}
	return filepath.Join(resolvedParent, filepath.Base(path)), nil
}
