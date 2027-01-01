package worktrees

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

const (
	leftoverAttempts = 20
	leftoverInterval = 100 * time.Millisecond
	// An empty folder a program still holds is removed later, for as long as
	// a user may take to close that program.
	heldFolderAttempts = 360
	heldFolderInterval = 10 * time.Second
)

// removeLeftover removes the folder of a worktree git no longer knows, with
// its content only when forced, waiting a little for the processes just
// stopped to let it go. Empty folders a program still holds are no reason to
// keep a task: they go once the program lets go of them.
func removeLeftover(worktreePath string, force bool) error {
	remove := os.RemoveAll
	if gitcommand.Exposed(filepath.Dir(worktreePath)) {
		// Its parent could be a link by now, to a folder that is not ours.
		parent, err := gitcommand.OpenFolder(filepath.Dir(worktreePath), ".", false)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		defer func() { _ = parent.Close() }()
		remove = func(path string) error { return parent.RemoveAll(filepath.Base(path)) }
	}
	var err error
	for attempt := 0; attempt < leftoverAttempts; attempt++ {
		if force {
			err = remove(worktreePath)
		} else {
			err = removeEmptyFolders(worktreePath)
		}
		if err == nil {
			return nil
		}
		time.Sleep(leftoverInterval)
	}
	if !holdsNoFile(worktreePath) {
		return err
	}
	go removeOnceReleased(worktreePath, heldFolderAttempts, heldFolderInterval)
	return nil
}

// removeOnceReleased tries again and again to remove empty folders. It stops
// as soon as a file shows there: the folder serves again.
func removeOnceReleased(path string, attempts int, interval time.Duration) {
	for attempt := 0; attempt < attempts && holdsNoFile(path); attempt++ {
		if removeEmptyFolders(path) == nil {
			return
		}
		time.Sleep(interval)
	}
}

// foldersIn lists a folder and those inside it, and tells whether they hold
// nothing else. What cannot be read counts as a file.
func foldersIn(path string) (folders []string, empty bool) {
	empty = true
	err := filepath.WalkDir(path, func(found string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			empty = false
			return filepath.SkipAll
		}
		folders = append(folders, found)
		return nil
	})
	return folders, empty && err == nil
}

func holdsNoFile(path string) bool {
	_, empty := foldersIn(path)
	return empty
}

// removeEmptyFolders removes a folder holding nothing but folders, and fails
// on any other one without touching it.
func removeEmptyFolders(path string) error {
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	folders, empty := foldersIn(path)
	if !empty {
		return errors.New("it still holds files")
	}
	// The innermost first.
	slices.Reverse(folders)
	for _, folder := range folders {
		// Never RemoveAll: a file written meanwhile must stay.
		if err := os.Remove(folder); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

// leftoverFailure tells why the folder of a worktree stays.
func leftoverFailure(worktreePath string, err error) error {
	if usedByAProgram(err) {
		// Windows names the file, which helps to find the program.
		held := worktreePath
		var pathError *fs.PathError
		if errors.As(err, &pathError) {
			held = pathError.Path
		}
		return failures.Wrap(failures.KindInUse,
			"a program still uses "+held+". Close it, such as an editor, a terminal or a development server, then try again.", err)
	}
	return failures.Wrap(failures.KindConflict, "could not remove "+worktreePath+": "+err.Error(), err)
}
