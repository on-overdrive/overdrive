package codereview

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/workspacepath"
)

const (
	newFilePermissions   = 0o644
	newFolderPermissions = 0o755
)

// SaveFile writes the text of a file of the worktree, as the user edited it
// in the review, when the file still holds the text the review loaded: an
// agent may have changed it since. A file written with Windows line endings
// keeps them.
func SaveFile(worktreePath string, path string, content string, loaded string) error {
	location, err := workspacepath.Resolve(worktreePath, path)
	if err != nil {
		return err
	}
	changed := failures.New(failures.KindConflict, path+" changed on disk since the review loaded it")
	permissions := fs.FileMode(newFilePermissions)
	existing, err := os.ReadFile(location)
	switch {
	case err == nil:
		if unixLineEndings(string(existing)) != unixLineEndings(loaded) {
			return changed
		}
		information, statError := os.Stat(location)
		if statError == nil {
			permissions = information.Mode().Perm()
		}
		if strings.Contains(string(existing), "\r\n") {
			content = strings.ReplaceAll(unixLineEndings(content), "\n", "\r\n")
		}
	case errors.Is(err, fs.ErrNotExist):
		if loaded != "" {
			return changed
		}
	default:
		return failures.Wrap(failures.KindNotFound, "could not read "+path, err)
	}
	if err := os.MkdirAll(filepath.Dir(location), newFolderPermissions); err != nil {
		return fmt.Errorf("creating the folder of %s: %w", path, err)
	}
	if err := os.WriteFile(location, []byte(content), permissions); err != nil {
		return fmt.Errorf("saving %s: %w", path, err)
	}
	return nil
}

func unixLineEndings(text string) string {
	return strings.ReplaceAll(text, "\r\n", "\n")
}
