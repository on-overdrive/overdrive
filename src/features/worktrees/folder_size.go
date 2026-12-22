package worktrees

import (
	"context"
	"fmt"
	"io/fs"
	"path/filepath"
)

// folderSize adds up the sizes of the files in a folder, dependencies and
// build output included. Symbolic links are not followed, and what cannot be
// read, or goes away meanwhile, is left out.
func folderSize(ctx context.Context, path string) (int64, error) {
	root, err := filepath.EvalSymlinks(path)
	if err != nil {
		return 0, fmt.Errorf("measure folder: %w", err)
	}
	var total int64
	err = filepath.WalkDir(root, func(found string, entry fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			if found == root {
				return err
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		if information, err := entry.Info(); err == nil {
			total += information.Size()
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("measure folder: %w", err)
	}
	return total, nil
}
