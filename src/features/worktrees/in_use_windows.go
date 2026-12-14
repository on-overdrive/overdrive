//go:build windows

package worktrees

import (
	"errors"

	"golang.org/x/sys/windows"
)

// usedByAProgram reports whether Windows refused to remove a file because a
// program has it open, or works in it.
func usedByAProgram(err error) bool {
	return errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_LOCK_VIOLATION)
}
