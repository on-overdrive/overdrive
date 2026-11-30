//go:build windows

package terminals

import (
	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
	"golang.org/x/sys/windows/registry"
)

// wslDistributionsKey lists the installed WSL distributions, one subkey each.
const wslDistributionsKey = `Software\Microsoft\Windows\CurrentVersion\Lxss`

func loginShellArguments() []string {
	return []string{"-NoLogo"}
}

func shellDefinitions() []shellDefinition {
	return []shellDefinition{
		{Shell: Shell{Identifier: "windows-powershell", DisplayName: "Windows PowerShell"}, locate: executableNamed("powershell"), arguments: []string{"-NoLogo"}},
		{Shell: Shell{Identifier: "pwsh", DisplayName: "PowerShell"}, locate: executableNamed("pwsh"), arguments: []string{"-NoLogo"}},
		{Shell: Shell{Identifier: "cmd", DisplayName: "Command Prompt"}, locate: executableNamed("cmd")},
		// CHERE_INVOKING keeps the login profile from moving to the home folder.
		{Shell: Shell{Identifier: "git-bash", DisplayName: "Git Bash"}, locate: executablelookup.GitBash, arguments: []string{"--login", "-i"}, environment: map[string]string{"CHERE_INVOKING": "1"}},
		{Shell: Shell{Identifier: "wsl", DisplayName: "WSL"}, locate: windowsSubsystemForLinux},
	}
}

// windowsSubsystemForLinux finds wsl.exe when a distribution is installed:
// Windows ships the executable even without one.
func windowsSubsystemForLinux() (string, bool) {
	path, err := executablelookup.Find("wsl")
	if err != nil {
		return "", false
	}
	key, err := registry.OpenKey(registry.CURRENT_USER, wslDistributionsKey, registry.ENUMERATE_SUB_KEYS)
	if err != nil {
		return "", false
	}
	defer key.Close()
	distributions, err := key.ReadSubKeyNames(1)
	return path, err == nil && len(distributions) > 0
}
