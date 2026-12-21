package claudecode

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"

	"github.com/overdrive-app/overdrive/src/features/agents"
	"github.com/overdrive-app/overdrive/src/shared/confinement"
	"github.com/overdrive-app/overdrive/src/shared/pathidentity"
)

const (
	// confinedSystem is the system where Claude Code has no sandbox of its
	// own: Overdrive confines the whole agent instead of its commands.
	confinedSystem = "windows"
	// gitBashVariable tells Claude Code which Git Bash to run.
	gitBashVariable = "CLAUDE_CODE_GIT_BASH_PATH"
	// updaterVariable keeps Claude Code from updating itself, which takes
	// writing where it is installed.
	updaterVariable = "DISABLE_AUTOUPDATER"

	temporaryFolderName       = "overdrive-sandbox"
	temporaryFolderNameLength = 16
)

// protectedConfiguration are the parts of the configuration of Claude Code
// that tell it what to run or to believe: changed from the sandbox, they would
// act in the next agent that runs without one.
var protectedConfiguration = []string{
	"settings.json", "settings.local.json", "CLAUDE.md", "hooks", "commands", "agents", "skills", "plugins",
}

// protectedGitPaths are those of a repository that make git run a program.
var protectedGitPaths = []string{"hooks", "config"}

// UseGitCopiesFolder sets where the copies of Git the sandboxes use are kept.
func (provider *Provider) UseGitCopiesFolder(folder string) {
	provider.gitCopiesFolder = folder
}

func (provider *Provider) confinesAgent() bool {
	return provider.system == confinedSystem
}

// confine moves the sandbox of a request from Claude Code to its process,
// where it has none of its own.
func (provider *Provider) confine(request agents.LaunchRequest) (agents.LaunchRequest, *confinement.Confinement) {
	if request.Sandbox == nil || !provider.confinesAgent() {
		return request, nil
	}
	configuration, state := request.AccountDirectory, filepath.Join(request.AccountDirectory, globalConfigurationName)
	if configuration == "" {
		configuration, state = ConfigurationDirectory(), globalConfigurationFile()
	}
	protected := []string{}
	for _, name := range protectedConfiguration {
		protected = append(protected, filepath.Join(configuration, name))
	}
	if gitDirectory := agents.CommonGitDirectory(request.WorkingDirectory); gitDirectory != "" {
		for _, name := range protectedGitPaths {
			protected = append(protected, filepath.Join(gitDirectory, name))
		}
	}
	confined := &confinement.Confinement{
		WritableFolders: append([]string{request.WorkingDirectory, configuration}, request.Sandbox.WritableFolders...),
		CacheFolders:    request.Sandbox.CacheFolders,
		WritableFiles:   []string{state},
		ProtectedPaths:  protected,
		TemporaryFolder: temporaryFolderOf(request.WorkingDirectory),
		GitCopiesFolder: provider.gitCopiesFolder,
		GitBashVariable: gitBashVariable,
	}
	request.Sandbox = nil
	return request, confined
}

// temporaryFolderOf is the temporary folder of the agents of a worktree.
func temporaryFolderOf(workingDirectory string) string {
	digest := sha256.Sum256([]byte(pathidentity.Key(workingDirectory)))
	return filepath.Join(os.TempDir(), temporaryFolderName, hex.EncodeToString(digest[:])[:temporaryFolderNameLength])
}

// confinedEnvironment adds what Claude Code must know of its confinement.
func confinedEnvironment(variables map[string]string, confined *confinement.Confinement) map[string]string {
	if confined == nil {
		return variables
	}
	if variables == nil {
		variables = map[string]string{}
	}
	variables[updaterVariable] = "1"
	return variables
}
