//go:build windows

package terminalhost

import "os/exec"

// supported is false until a ConPTY owned by a separate process is tried on
// Windows: the terminals stay in the application.
const supported = false

func detach(*exec.Cmd) {}
