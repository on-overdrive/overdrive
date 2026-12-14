//go:build !windows

// Package elevation starts programs with the rights of an administrator,
// which Windows grants only after asking the user.
package elevation

import "github.com/overdrive-app/overdrive/src/shared/failures"

// Run only works on Windows.
func Run(systemProgram string, parameters string, visible bool) error {
	return failures.New(failures.KindInvalidInput, "only Windows runs programs as an administrator from here")
}
