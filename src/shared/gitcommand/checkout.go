package gitcommand

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
)

// How git names, in a tree, what is neither a plain file nor a folder.
const (
	programEntry    = "100755"
	linkEntry       = "120000"
	repositoryEntry = "160000"
)

// CheckOut writes the files of a worktree added without any, in a protected
// folder. Its sandbox would refuse those that name programs to run, and a
// filter must not write them either: Overdrive writes these first, as they were
// committed.
func (runner *Runner) CheckOut(ctx context.Context) error {
	if _, err := runner.Run(ctx, "read-tree", "HEAD"); err != nil {
		return err
	}
	if protection := currentProtection.Load(); protection.covers(runner.workingDirectory) && len(protection.Guarded) > 0 {
		if err := runner.writeGuarded(ctx, protection.Guarded); err != nil {
			return err
		}
	}
	_, err := runner.WithoutHooks().Run(ctx, "reset", "--hard", "--quiet")
	return err
}

func (runner *Runner) writeGuarded(ctx context.Context, guarded []string) error {
	listed, err := runner.Run(ctx, append([]string{"ls-files", "--stage", "-z", "--"}, guardedPatterns(guarded)...)...)
	if err != nil || listed == "" {
		return err
	}
	for entry := range strings.SplitSeq(strings.TrimSuffix(listed, "\x00"), "\x00") {
		description, path, _ := strings.Cut(entry, "\t")
		fields := strings.Fields(description)
		if len(fields) < 2 || fields[0] == repositoryEntry {
			continue
		}
		content, err := runner.Run(ctx, "cat-file", "blob", fields[1])
		if err == nil {
			err = runner.writeEntry(path, fields[0], content)
		}
		if err != nil {
			return fmt.Errorf("writing %s: %w", path, err)
		}
	}
	// git would write again a file it does not know to be as committed.
	_, err = runner.WithoutHooks().Run(ctx, "update-index", "-q", "--ignore-missing", "--refresh")
	return err
}

// guardedPatterns are those of the files as git takes them. Some disks take a
// name in any case.
func guardedPatterns(guarded []string) []string {
	patterns := make([]string, 0, len(guarded))
	for _, path := range guarded {
		patterns = append(patterns, ":(top,icase)"+path)
	}
	return patterns
}

func (runner *Runner) writeEntry(path string, kind string, content string) (err error) {
	native := filepath.FromSlash(path)
	folder, err := OpenFolder(runner.workingDirectory, filepath.Dir(native), true)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, folder.Close()) }()
	name := filepath.Base(native)
	if kind == linkEntry {
		return folder.Symlink(content, name)
	}
	mode := fs.FileMode(0o644)
	if kind == programEntry {
		mode = 0o755
	}
	return WriteFile(folder, name, strings.NewReader(content), mode)
}
