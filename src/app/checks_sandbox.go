package app

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/features/agents"
	"github.com/overdrive-app/overdrive/src/features/checks"
	"github.com/overdrive-app/overdrive/src/features/sandboxexits"
	"github.com/overdrive-app/overdrive/src/shared/applicationpaths"
	"github.com/overdrive-app/overdrive/src/shared/confinement"
)

// worktreeRoot is how a grant names the root of a worktree, where the checks
// run.
const worktreeRoot = "."

// hiddenCredentials are, under the home folder, those Claude Code hides from
// the commands it runs in its sandbox.
var hiddenCredentials = []string{
	".ssh", ".aws", ".config/gcloud", ".azure", ".okta", ".vault-token", ".gnupg",
	".terraform.d/credentials.tfrc.json", ".terraformrc",
	".claude*/.credentials.json*", ".claude*/.device-keys.json",
}

// hiddenLinuxPaths hold, under the home folder, the socket of Docker Desktop,
// which starts programs with the rights of the user. On macOS no socket outside
// the sandbox is in reach.
var hiddenLinuxPaths = []string{".docker/desktop"}

// protectedWorktreePaths are, in a worktree, those that tell an agent what to
// run, or git where its folder is: changed from the sandbox, they would act in
// what runs without one.
var protectedWorktreePaths = []string{
	".claude/settings.json", ".claude/settings.local.json", ".claude/hooks", ".claude/skills", ".claude/commands", ".claude/agents", ".mcp.json",
}

// protectedGitPaths are, in the git folder worktrees share, those that make git
// run a program.
var protectedGitPaths = []string{"hooks", "config"}

// otherWorktrees is the folder where that git folder keeps those of its
// worktrees.
const otherWorktrees = "worktrees"

// protectedOwnGitPaths are those of the git folder of one worktree.
var protectedOwnGitPaths = []string{"config.worktree", "commondir", "gitdir"}

// checksSandbox confines what Overdrive runs for an agent in one of its
// sandboxes: the checks of its task, and the project it starts.
type checksSandbox struct {
	sessions conversationSessions
	grants   *sandboxexits.Repository
	paths    applicationpaths.Paths
}

// of returns the sandbox for the checks of a task; nil when its agent runs
// free, or has a sandbox Overdrive did not set, as that of Codex.
func (source checksSandbox) of(task domain.Task) (*checks.Sandbox, error) {
	session, found, err := source.sessions.LatestSession(task.ID, domain.AgentTerminalID(task.ID))
	if err != nil {
		return nil, fmt.Errorf("reading whether the agent runs in a sandbox: %w", err)
	}
	if !found || session.Sandbox != domain.SandboxChoiceOn {
		return nil, nil
	}
	confined, err := source.confinement(task.WorktreePath)
	if err != nil {
		return nil, err
	}
	return &checks.Sandbox{
		Confinement:      confined,
		TemporaryFolders: source.paths.SandboxTemporaryDirectory(),
		Allowed: func(command string) (bool, error) {
			return source.grants.HasGrant(task.ProjectID, command, worktreeRoot)
		},
	}, nil
}

// confinement is what the commands of an agent in a worktree may do on this
// computer.
func (source checksSandbox) confinement(worktree string) (confinement.Command, error) {
	homeDirectory, err := os.UserHomeDir()
	if err != nil {
		return confinement.Command{}, fmt.Errorf("finding the credentials to hide from the sandbox: %w", err)
	}
	return source.confinementOf(runtime.GOOS, worktree, homeDirectory), nil
}

// confinementOf is what the commands of an agent in a worktree may do.
func (source checksSandbox) confinementOf(system string, worktree string, homeDirectory string) confinement.Command {
	sandbox := agents.NewSandbox(worktree, homeDirectory)
	confined := confinement.Command{
		Confinement: confinement.Confinement{
			WritableFolders: append([]string{worktree}, sandbox.WritableFolders...),
			CacheFolders:    sandbox.CacheFolders,
			GitCopiesFolder: source.paths.SandboxProgramsDirectory(),
		},
		// The data of Overdrive holds what gives its command line its rights.
		HiddenPaths: []string{source.paths.Root},
	}
	own, common := agents.GitDirectories(worktree)
	if common != "" {
		confined.ProtectedPaths = append(confined.ProtectedPaths, pathsIn(common, protectedGitPaths)...)
	}
	if system == "windows" {
		// What is protected there is so for the agents that run too: only what
		// their own sandbox protects.
		return confined
	}
	confined.ProtectedPaths = append(confined.ProtectedPaths, pathsIn(worktree, protectedWorktreePaths)...)
	if own != common {
		confined.WritableFolders = append(confined.WritableFolders, own)
		confined.ProtectedPaths = append(confined.ProtectedPaths, filepath.Join(common, otherWorktrees))
		confined.ProtectedPaths = append(confined.ProtectedPaths, pathsIn(own, protectedOwnGitPaths)...)
	}
	gitEntry := filepath.Join(worktree, ".git")
	if information, err := os.Lstat(gitEntry); err == nil && !information.IsDir() {
		confined.ProtectedPaths = append(confined.ProtectedPaths, gitEntry)
	}
	for _, pattern := range pathsIn(homeDirectory, hiddenCredentials) {
		// Only a pattern that is wrong fails.
		found, _ := filepath.Glob(pattern)
		confined.HiddenPaths = append(confined.HiddenPaths, found...)
	}
	if system == "linux" {
		confined.HiddenPaths = append(confined.HiddenPaths, pathsIn(homeDirectory, hiddenLinuxPaths)...)
		confined.Starter = []string{hookExecutable(), confinedProgramCommand}
	}
	return confined
}

func pathsIn(folder string, names []string) []string {
	paths := make([]string, 0, len(names))
	for _, name := range names {
		paths = append(paths, filepath.Join(folder, filepath.FromSlash(name)))
	}
	return paths
}
