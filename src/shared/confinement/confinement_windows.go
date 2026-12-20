//go:build windows

package confinement

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"github.com/overdrive-app/overdrive/src/shared/pathidentity"
)

const temporaryFolderMode = 0o700

// Prepare opens the paths to the sandbox, then returns the attributes that
// start a process confined to them, and a function to call once it started.
// It fails rather than confine less than asked.
func (confinement Confinement) Prepare() (*syscall.SysProcAttr, func(), error) {
	if err := confinement.validate(); err != nil {
		return nil, nil, err
	}
	if err := os.MkdirAll(confinement.TemporaryFolder, temporaryFolderMode); err != nil {
		return nil, nil, fmt.Errorf("creating the temporary folder of the sandbox: %w", err)
	}
	protected, err := confinement.open()
	if err != nil {
		return nil, nil, err
	}
	token, err := lowToken(protected)
	if err != nil {
		return nil, nil, err
	}
	return &syscall.SysProcAttr{Token: syscall.Token(token)}, func() { _ = token.Close() }, nil
}

// open lets the sandbox write to its paths but the protected ones, and
// reports whether there are any.
func (confinement Confinement) open() (bool, error) {
	protected, err := resolvedPaths(confinement.ProtectedPaths)
	if err != nil {
		return false, err
	}
	// The protected paths go first: they are never open, even for a moment.
	for _, path := range protected {
		if err := protect(path); err != nil {
			return false, fmt.Errorf("protecting %s from the sandbox: %w", path, err)
		}
	}
	for _, folder := range append([]string{confinement.TemporaryFolder}, confinement.WritableFolders...) {
		resolved, err := filepath.EvalSymlinks(folder)
		if err != nil {
			return false, fmt.Errorf("finding a folder of the sandbox: %w", err)
		}
		if err := openFolder(resolved, protected); err != nil {
			return false, fmt.Errorf("letting the sandbox write to %s: %w", folder, err)
		}
	}
	files, err := resolvedPaths(confinement.WritableFiles)
	if err != nil {
		return false, err
	}
	for _, file := range files {
		if err := openFile(file); err != nil {
			return false, fmt.Errorf("letting the sandbox write to %s: %w", file, err)
		}
	}
	return len(protected) > 0, nil
}

// resolvedPaths follows the links of the paths that exist.
func resolvedPaths(paths []string) ([]string, error) {
	resolved := []string{}
	for _, path := range paths {
		target, err := filepath.EvalSymlinks(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("finding a path of the sandbox: %w", err)
		}
		resolved = append(resolved, target)
	}
	return resolved, nil
}

func isOneOf(path string, paths []string) bool {
	for _, other := range paths {
		if pathidentity.Same(path, other) {
			return true
		}
	}
	return false
}
