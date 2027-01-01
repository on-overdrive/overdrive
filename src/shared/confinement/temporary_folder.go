package confinement

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

const (
	temporaryFolderMode = 0o700
	// abandonedFolderAge is longer than any confined command runs.
	abandonedFolderAge = 24 * time.Hour
)

// MakeTemporaryFolder makes the temporary folder of one confined command in a
// folder of Overdrive, made when missing. No agent in a sandbox may write to
// that parent: in the shared temporary folder, a program an agent left could
// replace the new folder by a link, and the sandbox open what it leads to.
//
// The function it returns removes the folder, to call once the command ended.
func MakeTemporaryFolder(parent string) (string, func(), error) {
	if !filepath.IsAbs(parent) {
		// Empty, it would name the shared temporary folder.
		return "", nil, errors.New("the temporary folder of a sandbox needs a folder of Overdrive to be in")
	}
	if err := os.MkdirAll(parent, temporaryFolderMode); err != nil {
		return "", nil, fmt.Errorf("making the folder of the temporary ones: %w", err)
	}
	place, err := folderItself(parent)
	if err != nil {
		return "", nil, fmt.Errorf("finding the folder of the temporary ones: %w", err)
	}
	removeAbandoned(place)
	// The name is short, as the path of a socket may take about 100 characters.
	folder, err := os.MkdirTemp(place, "")
	if err != nil {
		return "", nil, fmt.Errorf("making the temporary folder of the sandbox: %w", err)
	}
	return folder, func() { removeFolder(folder) }, nil
}

// removeAbandoned removes what a stop of Overdrive left: nothing else empties
// this folder.
func removeAbandoned(parent string) {
	entries, err := os.ReadDir(parent)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if information, err := entry.Info(); err == nil && time.Since(information.ModTime()) > abandonedFolderAge {
			removeFolder(filepath.Join(parent, entry.Name()))
		}
	}
}

// removeFolder removes a folder without following the links it holds. A tool
// may have left folders nobody can write to, as Go does of its modules.
func removeFolder(folder string) {
	if os.RemoveAll(folder) == nil {
		return
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return
	}
	// A root changes nothing outside it, even through a link put there
	// meanwhile.
	_ = fs.WalkDir(root.FS(), ".", func(path string, entry fs.DirEntry, _ error) error {
		if entry != nil && entry.IsDir() {
			_ = root.Chmod(path, temporaryFolderMode)
		}
		return nil
	})
	_ = root.Close()
	_ = os.RemoveAll(folder)
}
