//go:build windows

package terminals

func loginShellArguments() []string {
	return []string{"-NoLogo"}
}
