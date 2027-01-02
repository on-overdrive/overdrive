package gitcommand

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const unlinkedDirectoryMode = 0o755

// Exposed reports whether an agent in a sandbox may write to a path, and so
// replace what is there by a link that leads elsewhere.
func Exposed(path string) bool {
	protection := currentProtection.Load()
	return protection != nil && protection.exposes(path)
}

// OpenFolder opens a folder to write in it outside the sandbox of the agents.
// It may follow a link to the base only where no agent can have left one, and
// none from the base to the folder, which is relative to it. What is done with
// the folder returned cannot leave it either. The folders that are missing are
// made when asked.
func OpenFolder(base string, relative string, create bool) (*os.Root, error) {
	base, err := filepath.Abs(base)
	if err != nil {
		return nil, err
	}
	// No agent can replace a folder it may write when it may not write the one
	// that holds it.
	start := base
	for parent := filepath.Dir(start); parent != start && Exposed(parent); parent = filepath.Dir(start) {
		start = parent
	}
	if start == base && create {
		if err := os.MkdirAll(base, unlinkedDirectoryMode); err != nil {
			return nil, err
		}
	}
	root, err := os.OpenRoot(start)
	if err != nil {
		return nil, err
	}
	way, err := filepath.Rel(start, filepath.Join(base, relative))
	if err != nil {
		return nil, errors.Join(err, root.Close())
	}
	return descend(root, way, create)
}

// descend goes from a folder to one it holds, and closes it.
func descend(root *os.Root, relative string, create bool) (*os.Root, error) {
	for name := range strings.SplitSeq(relative, string(filepath.Separator)) {
		if name == "." {
			continue
		}
		next, err := step(root, name, create)
		if err := errors.Join(err, root.Close()); err != nil {
			if next != nil {
				_ = next.Close()
			}
			return nil, err
		}
		root = next
	}
	return root, nil
}

func step(root *os.Root, name string, create bool) (*os.Root, error) {
	if create {
		if err := root.Mkdir(name, unlinkedDirectoryMode); err != nil && !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
	}
	expected, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	path := filepath.Join(root.Name(), name)
	if !expected.IsDir() {
		return nil, fmt.Errorf("%s is a link or a file, where a folder was expected", path)
	}
	next, err := root.OpenRoot(name)
	if err != nil {
		return nil, err
	}
	// It may have become a link since.
	if opened, err := next.Stat("."); err != nil || !os.SameFile(expected, opened) {
		return nil, errors.Join(fmt.Errorf("%s changed while it was opened", path), err, next.Close())
	}
	return next, nil
}

// WriteFile replaces a file of a folder opened with OpenFolder, at once. A link
// of that name is replaced, not followed.
func WriteFile(folder *os.Root, name string, content io.Reader, mode fs.FileMode) error {
	temporary := name + ".overdrive"
	if err := folder.Remove(temporary); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	file, err := folder.OpenFile(temporary, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	_, err = io.Copy(file, content)
	if err := errors.Join(err, file.Close()); err != nil {
		return errors.Join(err, folder.Remove(temporary))
	}
	return folder.Rename(temporary, name)
}

// WriteInside writes a file Overdrive makes in a worktree, such as the context
// of an agent, with the folders that hold it. Where an agent in a sandbox could
// have left links, or committed some, it follows none.
func WriteInside(worktree string, name string, content string, mode fs.FileMode) (err error) {
	if !mayHoldLinks(worktree) {
		path := filepath.Join(worktree, name)
		if err := os.MkdirAll(filepath.Dir(path), unlinkedDirectoryMode); err != nil {
			return err
		}
		return os.WriteFile(path, []byte(content), mode)
	}
	folder, err := OpenFolder(worktree, filepath.Dir(name), true)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, folder.Close()) }()
	return WriteFile(folder, filepath.Base(name), strings.NewReader(content), mode)
}

// RemoveInside removes a file WriteInside wrote, as careful of links.
func RemoveInside(worktree string, name string) (err error) {
	if !mayHoldLinks(worktree) {
		return os.Remove(filepath.Join(worktree, name))
	}
	folder, err := OpenFolder(worktree, filepath.Dir(name), false)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, folder.Close()) }()
	return folder.Remove(filepath.Base(name))
}

// RequireUnlinked fails when an agent in a sandbox could have left the link a
// folder is, or one on the way to it: what starts there would work where the
// link leads, and its sandbox open that.
func RequireUnlinked(folder string) error {
	if !mayHoldLinks(folder) {
		return nil
	}
	opened, err := OpenFolder(folder, ".", false)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return opened.Close()
}

func mayHoldLinks(worktree string) bool { return Protected(worktree) || Exposed(worktree) }
