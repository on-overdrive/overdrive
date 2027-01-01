package gitcommand

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/process"
)

// plainCommands run nothing a repository sets up. git config and the worktree
// commands below have to work on the repository as it is.
var plainCommands = []string{"check-ref-format", "clone", "config", "remote", "rev-parse"}

// plainWorktreeCommands only look at the list of worktrees.
var plainWorktreeCommands = []string{"list", "prune"}

func isPlain(command []string) bool {
	if len(command) == 0 || isOneOf(command, plainCommands) {
		return true
	}
	return command[0] == "worktree" && len(command) > 1 && slices.Contains(plainWorktreeCommands, command[1])
}

// confinedOptions leave out what would fail in a sandbox, or go on after it.
var confinedOptions = []string{
	"-c", "commit.gpgSign=false", "-c", "tag.gpgSign=false", "-c", "core.fsmonitor=false", "-c", "gc.auto=0", "-c", "maintenance.auto=false",
}

// keepPointers has Git LFS leave the pointer of a file it cannot download, as
// it has no network there, rather than stop the command.
const keepPointers = "GIT_LFS_SKIP_DOWNLOAD_ERRORS=1"

// errNoSandbox is why nothing runs where no sandbox was set.
var errNoSandbox = errors.New("no sandbox is set")

// SandboxError tells that a command did not run, as its sandbox could not
// start.
type SandboxError struct {
	Err error
}

func (sandboxError *SandboxError) Error() string {
	return fmt.Sprintf("the sandbox for what an agent wrote could not start, so nothing ran: %v", sandboxError.Err)
}

func (sandboxError *SandboxError) Unwrap() error { return sandboxError.Err }

// confined runs a command that writes files with the hooks, the filters and the
// merge drivers of the repository, in the sandbox of its agents.
func (protection *protection) confined(ctx context.Context, runner *Runner, input io.Reader, arguments []string, variables ...string) (string, error) {
	temporary, err := os.MkdirTemp("", "git-")
	if err != nil {
		return "", fmt.Errorf("making the temporary folder of the sandbox: %w", err)
	}
	defer func() { _ = os.RemoveAll(temporary) }()
	sandbox, err := protection.sandbox(runner, temporary)
	if err != nil {
		return "", &SandboxError{Err: err}
	}
	signer, err := protection.signer(ctx, runner.workingDirectory, arguments[commandPosition(arguments):])
	if err != nil {
		return "", err
	}
	events := filepath.Join(temporary, "events")
	command := prepare(ctx, runner.workingDirectory, input, invocation{
		arguments:   slices.Concat(confinedOptions, arguments),
		environment: append(variables, keepPointers, eventsVariable+"="+events),
	})
	process.StopWithChildren(command)
	release, err := sandbox.Apply(command)
	if err != nil {
		return "", &SandboxError{Err: err}
	}
	output, err := finish(command, arguments, nil)
	releaseError := release()
	if err != nil {
		if trialError := sandbox.Try(ctx); trialError != nil && ctx.Err() == nil {
			return "", &SandboxError{Err: trialError}
		}
		if hook := failedHook(events); hook != "" {
			err = &HookError{Hook: hook, Err: err}
		}
	}
	if err == nil && signer != nil {
		err = signer.sign(ctx)
	}
	return output, errors.Join(err, releaseError)
}

func (protection *protection) sandbox(runner *Runner, temporary string) (Sandbox, error) {
	if protection.Confine == nil {
		return nil, errNoSandbox
	}
	workplace := Workplace{Directory: runner.workingDirectory, Target: runner.target, TemporaryFolder: temporary}
	if layout, found := locateRepository(runner.workingDirectory); found && layout.worktree != "" {
		workplace.Directory = layout.worktree
	}
	return protection.Confine(workplace)
}

// Writing returns a runner for the same directory whose commands write a
// worktree there instead of its own, as those that add or remove one. Only the
// sandbox of a protected command needs to know.
func (runner *Runner) Writing(worktree string) *Runner {
	writing := *runner
	writing.target = worktree
	return &writing
}

// CheckOut writes the files of a worktree added without any, in a protected
// folder. Its sandbox would refuse those that name programs to run, and a
// filter must not write them either: they come first, without any program.
func (runner *Runner) CheckOut(ctx context.Context) error {
	if _, err := runner.Run(ctx, "read-tree", "HEAD"); err != nil {
		return err
	}
	if protection := currentProtection.Load(); protection.covers(runner.workingDirectory) && len(protection.Guarded) > 0 {
		arguments := []string{"ls-files", "-z", "--"}
		for _, path := range protection.Guarded {
			// Some disks take a name in any case.
			arguments = append(arguments, ":(top,icase)"+path)
		}
		guarded, err := runner.Run(ctx, arguments...)
		if err != nil {
			return err
		}
		if _, err := runner.RunWithInput(ctx, strings.NewReader(guarded), "checkout-index", "--index", "--force", "-z", "--stdin"); err != nil {
			return err
		}
	}
	_, err := runner.WithoutHooks().Run(ctx, "reset", "--hard", "--quiet")
	return err
}
