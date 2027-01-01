//go:build windows

package confinement

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
)

// Apply has a command that did not start yet run confined, as an agent is. The
// function it returns has to be called once the command ended.
func (confined Command) Apply(command *exec.Cmd) (func() error, error) {
	for _, folder := range confined.WritableFolders {
		// Prepare makes those that are missing.
		if _, err := folderItself(folder); err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("finding a folder of the sandbox: %w", err)
		}
	}
	attributes, release, err := confined.Prepare()
	if err != nil {
		return nil, err
	}
	if command.SysProcAttr == nil {
		command.SysProcAttr = attributes
	} else {
		command.SysProcAttr.Token = attributes.Token
	}
	if command.Env == nil {
		command.Env = os.Environ()
	}
	command.Env = confined.Environment(command.Env)
	return func() error { release(); return nil }, nil
}
