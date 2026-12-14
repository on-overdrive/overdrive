//go:build windows

// Package elevation starts programs with the rights of an administrator,
// which Windows grants only after asking the user.
package elevation

import (
	"errors"
	"path/filepath"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"golang.org/x/sys/windows"
)

// Run starts a program of Windows as an administrator, with a window or
// without. It returns once the user answered, not once the program ended. The
// program is named by its path in the system folder, so that nothing found
// elsewhere runs with these rights.
func Run(systemProgram string, parameters string, visible bool) error {
	systemDirectory, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	verb, err := windows.UTF16PtrFromString("runas")
	if err != nil {
		return err
	}
	program, err := windows.UTF16PtrFromString(filepath.Join(systemDirectory, systemProgram))
	if err != nil {
		return err
	}
	arguments, err := windows.UTF16PtrFromString(parameters)
	if err != nil {
		return err
	}
	show := int32(windows.SW_HIDE)
	if visible {
		show = windows.SW_SHOWNORMAL
	}
	err = windows.ShellExecute(0, verb, program, arguments, nil, show)
	if errors.Is(err, windows.ERROR_CANCELLED) {
		return failures.Wrap(failures.KindDenied, "Windows was not allowed to go on as an administrator", err)
	}
	return err
}
