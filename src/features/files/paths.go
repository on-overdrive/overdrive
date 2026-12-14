package files

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// resolveInside returns the real path of a file of the folder. A saved layout
// can carry any path, so this is the only guard keeping reads and writes in
// the workspace: absolute paths, "..", and symbolic links leaving it are refused.
func resolveInside(folder string, path string) (string, error) {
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
	resolved, err := filepath.EvalSymlinks(target)
	if errors.Is(err, fs.ErrNotExist) {
		parent, parentErr := filepath.EvalSymlinks(filepath.Dir(target))
		if parentErr != nil {
			return "", outside
		}
		resolved = filepath.Join(parent, filepath.Base(target))
	} else if err != nil {
		return "", failures.Wrap(failures.KindInvalidInput, "the path cannot be resolved", err)
	}
	relative, err := filepath.Rel(root, resolved)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", outside
	}
	return resolved, nil
}
