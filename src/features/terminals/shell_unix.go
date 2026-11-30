//go:build !windows

package terminals

// loginShellArguments starts the shell as a login shell so it reads the
// user's profile.
func loginShellArguments() []string {
	return []string{"-l"}
}

func shellDefinitions() []shellDefinition {
	return []shellDefinition{
		{Shell: Shell{Identifier: "bash", DisplayName: "Bash"}, locate: executableNamed("bash"), arguments: loginShellArguments()},
		{Shell: Shell{Identifier: "zsh", DisplayName: "Zsh"}, locate: executableNamed("zsh"), arguments: loginShellArguments()},
		{Shell: Shell{Identifier: "fish", DisplayName: "Fish"}, locate: executableNamed("fish"), arguments: loginShellArguments()},
	}
}
