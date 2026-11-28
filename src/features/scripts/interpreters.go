package scripts

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/overdrive-app/overdrive/src/shared/executablelookup"
)

// interpreterDefinition knows how to find an interpreter and run a file
// with it.
type interpreterDefinition struct {
	identifier  string
	displayName string
	language    string
	extension   string
	// operatingSystems limits it to some systems; empty means every one.
	operatingSystems []string
	// executables are tried in order.
	executables []string
	// arguments come before the script file.
	arguments []string
}

const windows = "windows"

var interpreterDefinitions = []interpreterDefinition{
	{identifier: "bash", displayName: "Bash", language: "shell", extension: ".sh", executables: []string{"bash"}},
	{identifier: "zsh", displayName: "Zsh", language: "shell", extension: ".zsh", executables: []string{"zsh"}},
	{identifier: "sh", displayName: "sh", language: "shell", extension: ".sh", executables: []string{"sh"}},
	{identifier: "fish", displayName: "Fish", language: "shell", extension: ".fish", executables: []string{"fish"}},
	{identifier: "git-bash", displayName: "Git Bash", language: "shell", extension: ".sh", operatingSystems: []string{windows}},
	{identifier: "pwsh", displayName: "PowerShell", language: "powershell", extension: ".ps1", executables: []string{"pwsh"}, arguments: []string{"-NoLogo", "-File"}},
	{identifier: "windows-powershell", displayName: "Windows PowerShell", language: "powershell", extension: ".ps1", operatingSystems: []string{windows}, executables: []string{"powershell"}, arguments: []string{"-NoLogo", "-ExecutionPolicy", "Bypass", "-File"}},
	{identifier: "cmd", displayName: "Command Prompt", language: "batch", extension: ".cmd", operatingSystems: []string{windows}, executables: []string{"cmd"}, arguments: []string{"/c"}},
	{identifier: "python", displayName: "Python", language: "python", extension: ".py", executables: []string{"python3", "python"}},
	{identifier: "node", displayName: "Node.js", language: "javascript", extension: ".mjs", executables: []string{"node"}},
}

func findDefinition(identifier string) (interpreterDefinition, bool) {
	for _, definition := range interpreterDefinitions {
		if definition.identifier == identifier {
			return definition, true
		}
	}
	return interpreterDefinition{}, false
}

func (definition interpreterDefinition) supported() bool {
	if len(definition.operatingSystems) == 0 {
		return true
	}
	for _, system := range definition.operatingSystems {
		if system == runtime.GOOS {
			return true
		}
	}
	return false
}

// executable returns the path of the interpreter, or false when it is not
// installed.
func (definition interpreterDefinition) executable() (string, bool) {
	if definition.identifier == "git-bash" {
		return gitBash()
	}
	for _, name := range definition.executables {
		if path, err := executablelookup.Find(name); err == nil {
			return path, true
		}
	}
	return "", false
}

// command runs the script file.
func (definition interpreterDefinition) command(executable string, scriptFile string) []string {
	command := append([]string{executable}, definition.arguments...)
	return append(command, scriptFile)
}

// gitBash finds the bash of Git for Windows, next to git or in its usual
// installation folders.
func gitBash() (string, bool) {
	candidates := []string{}
	if git, err := executablelookup.Find("git"); err == nil {
		// git.exe lives in Git\cmd or Git\bin; bash.exe in Git\bin.
		candidates = append(candidates, filepath.Join(filepath.Dir(filepath.Dir(git)), "bin", "bash.exe"))
	}
	for _, variable := range []string{"ProgramFiles", "ProgramFiles(x86)", "LocalAppData"} {
		if root := os.Getenv(variable); root != "" {
			candidates = append(candidates,
				filepath.Join(root, "Git", "bin", "bash.exe"),
				filepath.Join(root, "Programs", "Git", "bin", "bash.exe"))
		}
	}
	for _, candidate := range candidates {
		if information, err := os.Stat(candidate); err == nil && !information.IsDir() {
			return candidate, true
		}
	}
	return "", false
}
