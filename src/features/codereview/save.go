package codereview

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	newFilePermissions   = 0o644
	newFolderPermissions = 0o755
)

// SaveFile writes the text of a file of the worktree, as the user edited it
// in the review. A file written with Windows line endings keeps them.
func SaveFile(worktreePath string, path string, content string) error {
	if !filepath.IsLocal(filepath.FromSlash(path)) {
		return failures.New(failures.KindInvalidInput, path+" is not a file of the worktree")
	}
	location := filepath.Join(worktreePath, filepath.FromSlash(path))
	permissions := fs.FileMode(newFilePermissions)
	existing, err := os.ReadFile(location)
	switch {
	case err == nil:
		information, statError := os.Stat(location)
		if statError == nil {
			permissions = information.Mode().Perm()
		}
		if strings.Contains(string(existing), "\r\n") {
			content = strings.ReplaceAll(strings.ReplaceAll(content, "\r\n", "\n"), "\n", "\r\n")
		}
	case !errors.Is(err, fs.ErrNotExist):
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
