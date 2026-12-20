//go:build !windows

package confinement

import (
	"errors"
	"syscall"
)

// Prepare only works on Windows.
func (confinement Confinement) Prepare() (*syscall.SysProcAttr, func(), error) {
	return nil, nil, errors.New("only Windows confines processes from here")
}
