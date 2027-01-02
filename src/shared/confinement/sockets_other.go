//go:build !linux

package confinement

import "errors"

// RunApart is for Linux alone: elsewhere no socket is without a file.
func RunApart([]string) error {
	return errors.New("only the sandbox of Linux starts its programs this way")
}
