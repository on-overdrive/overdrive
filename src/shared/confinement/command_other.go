//go:build !windows && !darwin && !linux

package confinement

import (
	"errors"
	"os/exec"
)

// Apply always fails: Overdrive knows no sandbox of this system.
func (confined Command) Apply(*exec.Cmd) (func() error, error) {
	return nil, errors.New("no sandbox is known for this system")
}
