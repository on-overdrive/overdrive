//go:build windows

package worktrees

import "golang.org/x/sys/windows"

// inUseError is what the system answers for a file a program uses.
var inUseError error = windows.ERROR_SHARING_VIOLATION
