//go:build !windows

package worktrees

import (
	"errors"
	"syscall"
)

// usedByAProgram reports whether a file could not be removed because a
// program uses it, which other systems than Windows seldom mind.
func usedByAProgram(err error) bool {
	return errors.Is(err, syscall.EBUSY)
}
