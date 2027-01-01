package worktrees

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

// copySharedFiles copies untracked files and directories, such as ".env",
// from the repository into the worktree. Missing entries are skipped; paths
// leaving the repository are refused. Where an agent in a sandbox could write,
// so are those a link of the worktree leads elsewhere: it may have committed it.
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

		target := copyTarget{worktree: worktreePath, unlinked: gitcommand.Protected(repositoryPath)}
		if information.IsDir() {
			err = target.copyDirectory(source, cleaned)
		} else {
			err = target.copyFile(source, cleaned, information.Mode())
		}
		if err != nil {
			return fmt.Errorf("copying shared file %s: %w", relativePath, err)
		}
	}
	return nil
}

// copyTarget is the worktree the files go to.
type copyTarget struct {
	worktree string
	// unlinked tells to follow no link there.
	unlinked bool
}

func (target copyTarget) copyDirectory(source string, destination string) error {
	return filepath.WalkDir(source, func(path string, entry fs.DirEntry, walkError error) error {
		if walkError != nil {
			return walkError
		}
		relative, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		place := filepath.Join(destination, relative)
		if entry.IsDir() {
			return target.makeFolder(place)
		}
		information, err := entry.Info()
		if err != nil {
			return err
		}
		return target.copyFile(path, place, information.Mode())
	})
}

func (target copyTarget) makeFolder(path string) error {
	if !target.unlinked {
		return os.MkdirAll(filepath.Join(target.worktree, path), 0o755)
	}
	folder, err := gitcommand.OpenFolder(target.worktree, path, true)
	if err != nil {
		return err
	}
	return folder.Close()
}

func (target copyTarget) copyFile(source string, path string, mode fs.FileMode) error {
	if target.unlinked {
		return target.copyUnlinked(source, path, mode)
	}
	destination := filepath.Join(target.worktree, path)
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

func (target copyTarget) copyUnlinked(source string, path string, mode fs.FileMode) (err error) {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer func() { _ = input.Close() }()
	folder, err := gitcommand.OpenFolder(target.worktree, filepath.Dir(path), true)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, folder.Close()) }()
	return gitcommand.WriteFile(folder, filepath.Base(path), input, mode.Perm())
}
