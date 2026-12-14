//go:build !windows

package worktrees

import "syscall"

// inUseError is what the system answers for a file a program uses.
var inUseError error = syscall.EBUSY
