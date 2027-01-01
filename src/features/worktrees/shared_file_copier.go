package worktrees

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// copySharedFiles copies untracked files and directories, such as ".env",
// from the repository into the worktree. Missing entries are skipped; paths
// leaving the repository are refused.
func copySharedFiles(repositoryPath string, worktreePath string, relativePaths []string) error {
	for _, relativePath := range relativePaths {
		cleaned := filepath.Clean(relativePath)
		if filepath.IsAbs(cleaned) || cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(filepath.Separator)) {
			return fmt.Errorf("shared file %q must stay inside the repository", relativePath)
		}

		source := filepath.Join(repositoryPath, cleaned)
		information, err := os.Stat(source)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("reading shared file %s: %w", relativePath, err)
		}

		destination := filepath.Join(worktreePath, cleaned)
		if information.IsDir() {
			err = copyDirectory(source, destination)
		} else {
			err = copyFile(source, destination, information.Mode())
		}
		if err != nil {
			return fmt.Errorf("copying shared file %s: %w", relativePath, err)
		}
	}
	return nil
}

func copyDirectory(source string, destination string) error {
	return filepath.WalkDir(source, func(path string, entry fs.DirEntry, walkError error) error {
		if walkError != nil {
			return walkError
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		target := filepath.Join(destination, relative)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		information, err := entry.Info()
		if err != nil {
			return err
		}
		return copyFile(path, target, information.Mode())
	})
}

func copyFile(source string, destination string, mode fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return err
	}
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer func() { _ = input.Close() }()

	output, err := os.OpenFile(destination, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode.Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(output, input); err != nil {
		_ = output.Close()
		return err
	}
	return output.Close()
}
