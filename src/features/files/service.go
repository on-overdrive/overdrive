// Package files searches, reads and writes the files of a task's workspace.
package files

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/workspacepath"
)

const (
	maximumFileSize = 5 << 20
	// binaryProbeSize is how much of a file is looked at to tell it is binary.
	binaryProbeSize = 8000
)

// Service searches, reads and writes the files of workspaces.
type Service struct {
	worktrees Worktrees
}

// NewService returns a service over the workspaces the worktrees port finds.
func NewService(worktrees Worktrees) *Service {
	return &Service{worktrees: worktrees}
}

// FileContent is a file read, with the version to send back when saving it.
type FileContent struct {
	Text    string `json:"text"`
	Version string `json:"version"`
}

// Read returns the text of a file of the workspace.
func (service *Service) Read(taskID string, path string) (FileContent, error) {
	resolved, err := service.resolve(taskID, path)
	if err != nil {
		return FileContent{}, err
	}
	information, err := os.Stat(resolved)
	if errors.Is(err, fs.ErrNotExist) {
		return FileContent{}, failures.Wrap(failures.KindNotFound, "the file does not exist", err)
	}
	if err != nil {
		return FileContent{}, failures.Wrap(failures.KindInvalidInput, "the file cannot be read", err)
	}
	if information.IsDir() || information.Size() > maximumFileSize {
		return FileContent{}, failures.New(failures.KindInvalidInput, "the file is a folder or is above 5 MB")
	}
	content, err := os.ReadFile(resolved)
	if err != nil {
		return FileContent{}, failures.Wrap(failures.KindInvalidInput, "the file cannot be read", err)
	}
	if isBinary(content) {
		return FileContent{}, failures.New(failures.KindInvalidInput, "the file is binary")
	}
	return FileContent{Text: string(content), Version: versionOf(information)}, nil
}

// Write replaces the text of a file when it is still at the expected version,
// keeping its Windows line endings, and returns the new version. An empty
// expected version creates a file that does not exist yet.
func (service *Service) Write(taskID string, path string, text string, expectedVersion string) (string, error) {
	resolved, err := service.resolve(taskID, path)
	if err != nil {
		return "", err
	}
	current, existing := currentVersion(resolved)
	if current != expectedVersion {
		return "", failures.New(failures.KindConflict, "the file changed on disk")
	}
	mode := os.FileMode(0o644)
	if existing != nil {
		mode = existing.Mode().Perm()
		if onDisk, err := os.ReadFile(resolved); err == nil && bytes.Contains(onDisk, []byte("\r\n")) {
			text = strings.ReplaceAll(strings.ReplaceAll(text, "\r\n", "\n"), "\n", "\r\n")
		}
	}
	if err := replaceFile(resolved, []byte(text), mode); err != nil {
		return "", failures.Wrap(failures.KindInvalidInput, "the file cannot be written", err)
	}
	version, _ := currentVersion(resolved)
	return version, nil
}

// Version returns the version of a file, empty when it no longer exists.
func (service *Service) Version(taskID string, path string) (string, error) {
	resolved, err := service.resolve(taskID, path)
	if err != nil {
		return "", err
	}
	version, _ := currentVersion(resolved)
	return version, nil
}

func (service *Service) resolve(taskID string, path string) (string, error) {
	folder, err := service.worktree(taskID)
	if err != nil {
		return "", err
	}
	return workspacepath.Resolve(folder, path)
}

func (service *Service) worktree(taskID string) (string, error) {
	folder, err := service.worktrees.WorktreePath(taskID)
	if err != nil {
		return "", err
	}
	if folder == "" {
		return "", failures.New(failures.KindInvalidInput, "the task has no workspace")
	}
	return folder, nil
}

// currentVersion returns the version of a file and its information, empty
// and nil when it does not exist.
func currentVersion(path string) (string, os.FileInfo) {
	information, err := os.Stat(path)
	if err != nil {
		return "", nil
	}
	return versionOf(information), information
}

func versionOf(information os.FileInfo) string {
	return strconv.FormatInt(information.ModTime().UnixNano(), 10) + "-" + strconv.FormatInt(information.Size(), 10)
}

func isBinary(content []byte) bool {
	probe := content[:min(len(content), binaryProbeSize)]
	return bytes.IndexByte(probe, 0) >= 0
}

// replaceFile writes next to the file then renames over it, so a failure
// never leaves a half-written file.
func replaceFile(path string, content []byte, mode os.FileMode) error {
	temporary, err := os.CreateTemp(filepath.Dir(path), ".overdrive-write-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(temporary.Name()) }()
	_, writeErr := temporary.Write(content)
	closeErr := temporary.Close()
	if err := errors.Join(writeErr, closeErr, os.Chmod(temporary.Name(), mode)); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), path)
}
