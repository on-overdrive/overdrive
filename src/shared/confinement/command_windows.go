//go:build windows

package confinement

import (
	"os"
	"os/exec"
)

// Apply has a command that did not start yet run confined, as an agent is. The
// function it returns has to be called once the command ended.
func (confined Command) Apply(command *exec.Cmd) (func() error, error) {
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
