package gitcommand

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/overdrive-app/overdrive/src/shared/process"
)

// plainCommands run nothing a repository sets up, and change nothing in it.
var plainCommands = []string{"check-ref-format", "clone", "rev-parse"}

// plainForms are those of other commands that only look at the repository as it
// is.
var plainForms = map[string][]string{
	"config":   {"--get", "--get-all", "--get-regexp", "--list"},
	"remote":   {"--verbose", "get-url"},
	"worktree": {"list"},
}

func isPlain(command []string) bool {
	if len(command) == 0 || isOneOf(command, plainCommands) || len(command) == 1 && command[0] == "remote" {
		return true
	}
	return slices.ContainsFunc(plainForms[command[0]], func(form string) bool { return slices.Contains(command[1:], form) })
}

// confinedWithoutHooks runs a command that writes to the git folder in the
// sandbox, for what it finds there rather than for what it runs.
func (protection *protection) confinedWithoutHooks(ctx context.Context, runner *Runner, input io.Reader, arguments ...string) (string, error) {
	return protection.confined(ctx, runner, input, slices.Concat(hooksOff, arguments))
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
	given := arguments[commandPosition(arguments):]
	if err := protection.checkGuarded(ctx, runner, given); err != nil {
		return "", err
	}
	signer, err := protection.signer(ctx, runner, given)
	if err != nil {
		return "", err
	}
	// An agent may write to the folder of the temporary ones, and replace this
	// one by a link: it is made last, and looked at again before the start.
	temporary, err := os.MkdirTemp("", "git-")
	if err != nil {
		return "", fmt.Errorf("making the temporary folder of the sandbox: %w", err)
	}
	defer func() { _ = os.RemoveAll(temporary) }()
	made, err := os.Lstat(temporary)
	if err != nil {
		return "", err
	}
	sandbox, err := protection.sandbox(runner, temporary, administers(given))
	if err != nil {
		return "", &SandboxError{Err: err}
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
	if found, err := os.Lstat(temporary); err != nil || !os.SameFile(made, found) {
		return "", errors.Join(&SandboxError{Err: errors.New("its temporary folder was replaced")}, release())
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

// trySandbox tells whether the commands of a runner could be confined.
func (protection *protection) trySandbox(ctx context.Context, runner *Runner) error {
	temporary, err := os.MkdirTemp("", "git-")
	if err != nil {
		return fmt.Errorf("making the temporary folder of the sandbox: %w", err)
	}
	defer func() { _ = os.RemoveAll(temporary) }()
	sandbox, err := protection.sandbox(runner, temporary, false)
	if err == nil {
		err = sandbox.Try(ctx)
	}
	if err != nil {
		return &SandboxError{Err: err}
	}
	return nil
}

func (protection *protection) sandbox(runner *Runner, temporary string, administers bool) (Sandbox, error) {
	if protection.Confine == nil {
		return nil, errNoSandbox
	}
	workplace := Workplace{Directory: runner.workingDirectory, Target: runner.target, Administers: administers, TemporaryFolder: temporary}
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
