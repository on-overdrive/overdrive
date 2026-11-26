//go:build !windows

package terminals

// loginShellArguments starts the shell as a login shell so it reads the
// user's profile.
func loginShellArguments() []string {
	return []string{"-l"}
}
