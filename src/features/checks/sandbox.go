package checks

import (
	"context"
	"fmt"
	"runtime"

	"github.com/overdrive-app/overdrive/src/shared/confinement"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

// Sandbox holds the checks of an agent that runs in one: they run what the
// agent wrote.
type Sandbox struct {
	// Confinement is what they may do. Each run has a temporary folder of its
	// own.
	Confinement confinement.Command
	// TemporaryFolders is where these folders are made: no agent in a sandbox
	// may write there.
	TemporaryFolders string
	// Allowed reports whether the user lets the agents of the project run a
	// command outside their sandbox, at the root of the worktree, without
	// asking again.
	Allowed func(command string) (bool, error)
}

// git runs git in the worktree. The hooks an agent in a sandbox may have
// written do not run with the rights of Overdrive.
func (request Request) git() *gitcommand.Runner {
	runner := gitcommand.NewRunner(request.Directory)
	if request.Sandbox != nil {
		return runner.WithoutHooks()
	}
	return runner
}

// execute runs the command of the checks as the agent would have to, and never
// outside a sandbox it should have been in: it fails instead.
func (request Request) execute(ctx context.Context, command string) (Outcome, error) {
	if request.Sandbox == nil {
		return execute(ctx, command, request.Directory, timeLimit, nil)
	}
	allowed, err := request.Sandbox.Allowed(command)
	if err != nil {
		return Outcome{}, fmt.Errorf("reading what may run outside the sandbox: %w", err)
	}
	if allowed {
		outcome, err := execute(ctx, command, request.Directory, timeLimit, nil)
		outcome.Unconfined = true
		return outcome, err
	}
	temporary, remove, err := confinement.MakeTemporaryFolder(request.Sandbox.TemporaryFolders)
	if err != nil {
		return Outcome{}, err
	}
	defer remove()
	confined := request.Sandbox.Confinement
	confined.TemporaryFolder = temporary
	if err := confined.Try(ctx); err != nil {
		if ctx.Err() != nil {
			return Outcome{}, ctx.Err()
		}
		return Outcome{}, fmt.Errorf("the agent runs in a sandbox, and that of its checks could not start, so nothing ran: %w", err)
	}
	outcome, err := execute(ctx, command, request.Directory, timeLimit, &confined)
	if err == nil && !outcome.Passed {
		outcome.Output += "\n\n" + sandboxAdvice(runtime.GOOS, command)
	}
	return outcome, err
}

// sandboxAdvice helps to tell what the sandbox blocked from what is broken,
// and names the way out.
func sandboxAdvice(system string, command string) string {
	if system == "windows" {
		return "These checks ran in a sandbox, as their agent does: they write only to the worktree, its git repository, " +
			"the package caches and a temporary folder. If that is what failed, and not the work, tell the user, who can " +
			"run the agent without its sandbox."
	}
	return "These checks ran in a sandbox, as the commands of their agent do. They reach local ports only: no other network, " +
		"and no Docker. They write only to the worktree, its git repository, the package caches and a temporary folder, and read " +
		"no credentials. If that is what failed, and not the work, run exactly this command with the `sandbox_run` tool, from the " +
		"root of the worktree, and tell the user why: once they answer “Always for this project”, the checks run outside the " +
		"sandbox too.\n\n" + command
}
