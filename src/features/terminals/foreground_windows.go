//go:build windows

package terminals

import "github.com/aymanbagabas/go-pty"

// foregroundArguments is not available on Windows, where a console has no
// foreground process group.
func foregroundArguments(pty.Pty) []string {
	return nil
}
