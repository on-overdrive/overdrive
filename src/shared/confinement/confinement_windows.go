//go:build windows

package confinement

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"syscall"

	"github.com/overdrive-app/overdrive/src/shared/pathidentity"
)

const createdFolderMode = 0o700

// openingCaches keeps two agents that start together from going through the
// same caches twice.
var openingCaches sync.Mutex

// Open does what takes long the first time: it opens the folders to the
// sandbox and copies Git. Prepare does it too, at once when it is done. Open
// alone opens the caches, and returns before that ends.
func (confinement Confinement) Open() error {
	if _, err := confinement.open(); err != nil {
		return err
	}
	if len(confinement.CacheFolders) > 0 {
		go confinement.openCaches()
	}
	return nil
}

// openCaches opens the caches that exist. One that cannot be, or that is a
// link, stays read only: the sandbox only allows less.
func (confinement Confinement) openCaches() {
	openingCaches.Lock()
	defer openingCaches.Unlock()
	protected, err := resolvedPaths(confinement.ProtectedPaths)
	if err != nil {
		slog.Warn("opening the caches to the sandbox", "error", err)
		return
	}
	for _, cache := range confinement.CacheFolders {
		_, err := folderItself(cache)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err == nil {
			err = openItself(cache, protected)
		}
		if err != nil {
			slog.Warn("opening a cache to the sandbox", "folder", cache, "error", err)
		}
	}
}

// Prepare opens the paths to the sandbox, then returns the attributes that
// start a process confined to them, and a function to call once it started.
// It fails rather than confine less than asked.
func (confinement Confinement) Prepare() (*syscall.SysProcAttr, func(), error) {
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
	if err := confinement.validate(); err != nil {
		return false, err
	}
	folders := append([]string{confinement.TemporaryFolder}, confinement.WritableFolders...)
	for _, folder := range folders {
		if err := os.MkdirAll(folder, createdFolderMode); err != nil {
			return false, fmt.Errorf("creating a folder of the sandbox: %w", err)
		}
	}
	if err := confinement.refuseLinks(folders); err != nil {
		return false, err
	}
	if err := confinement.prepareGitCopy(); err != nil {
		return false, err
	}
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
	for _, folder := range folders {
		if err := openItself(folder, protected); err != nil {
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

// refuseLinks fails when a path to open is a link: a program of the low level
// may turn an empty folder it writes to into a junction, and what that leads to
// would open.
func (confinement Confinement) refuseLinks(folders []string) error {
	for _, folder := range folders {
		if _, err := folderItself(folder); err != nil {
			return fmt.Errorf("finding a folder of the sandbox: %w", err)
		}
	}
	for _, file := range confinement.WritableFiles {
		if Linked(file) {
			return fmt.Errorf("finding a file of the sandbox: %w", linkError(file))
		}
	}
	return nil
}

// openItself opens a folder that is no link, by the name Windows gives it.
func openItself(folder string, protected []string) error {
	resolved, err := filepath.EvalSymlinks(folder)
	if err != nil {
		return err
	}
	return openFolder(resolved, protected)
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

var errNothingWritable = errors.New("a confined process needs a writable folder and a temporary one")

func (confinement Confinement) validate() error {
	if len(confinement.WritableFolders) == 0 || confinement.TemporaryFolder == "" {
		return errNothingWritable
	}
	return nil
}
