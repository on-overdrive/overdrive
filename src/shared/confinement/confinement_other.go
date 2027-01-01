//go:build !windows

package confinement

import (
	"errors"
	"syscall"
)

var errOnlyWindows = errors.New("only Windows confines processes from here")

// Open only works on Windows.
func (confinement Confinement) Open() error {
	return errOnlyWindows
}

// Prepare only works on Windows.
func (confinement Confinement) Prepare() (*syscall.SysProcAttr, func(), error) {
	return nil, nil, errOnlyWindows
}

func (confinement Confinement) gitEnvironment(variables []string) []string {
	return variables
}
