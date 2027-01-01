package gitcommand

import (
	"context"
	"io"
	"slices"
	"strings"
)

// referenceCommands change what the repository knows of its commits: none of
// its hooks is wanted. They write to the git folder, where an agent may have
// left links, so they run in the sandbox all the same.
var referenceCommands = []string{"branch", "config", "read-tree", "remote", "symbolic-ref", "tag", "update-ref"}

func changesReferences(command []string) bool {
	return isOneOf(command, referenceCommands) || isOneOf(command, []string{"worktree"}) && len(command) > 1 && command[1] == "prune"
}

// administers tells the commands that change the configuration of the
// repository or its list of worktrees, which its sandbox protects from the
// others. They run nothing of the repository but what its configuration names,
// and who wrote that could write the configuration.
func administers(command []string) bool {
	return changesReferences(command) && slices.Contains([]string{"branch", "config", "remote", "worktree"}, command[0])
}

// changeReferences runs such a command.
func (protection *protection) changeReferences(ctx context.Context, runner *Runner, input io.Reader, arguments []string, position int) (string, error) {
	if !linksFiles && arguments[position] == "branch" {
		// The sandbox of Windows cannot let one command write the configuration
		// it keeps from the others. Folders can be linked there: this one is not
		// closed.
		prepared, err := overrideHooks(ctx, runner.workingDirectory, slices.Concat(ownOptions, arguments))
		if err != nil {
			return "", err
		}
		return execute(ctx, runner.workingDirectory, nil, prepared)
	}
	return protection.confinedWithoutHooks(ctx, runner, input, arguments...)
}

// forWriting keeps what a command that reaches a remote or signs needs of the
// repository. It has the settings of the user besides, with their programs.
func forWriting(setting setting) bool {
	return isHarmless(setting) || writingSettings[setting.kind()] || isTrustedWay(setting)
}

// writingSettings name no program either.
var writingSettings = map[string]bool{
	"author.email": true, "author.name": true, "branch.pushremote": true, "branch.rebase": true,
	"commit.gpgsign": true, "committer.email": true, "committer.name": true,
	"credential.usehttppath": true, "credential.username": true,
	"extensions.partialclone": true, "fetch.prune": true, "fetch.prunetags": true,
	"gpg.format": true, "http.extraheader": true, "http.postbuffer": true, "http.version": true,
	"push.autosetupremote": true, "push.default": true, "push.followtags": true, "push.useforceifincludes": true,
	"remote.mirror": true, "remote.partialclonefilter": true, "remote.promisor": true, "remote.prune": true,
	"remote.prunetags": true, "remote.push": true, "remote.pushdefault": true, "remote.pushurl": true,
	"remote.skipdefaultupdate": true, "remote.skipfetchall": true, "remote.tagopt": true, "remote.url": true,
	"url.insteadof": true, "url.pushinsteadof": true,
	"user.email": true, "user.name": true, "user.signingkey": true,
}

// branchSection holds what git remembers of each branch.
const branchSection = "branch"

// readsReferences tells the forms of the commands above that only look.
func readsReferences(command []string) bool {
	switch {
	case isOneOf(command, []string{"symbolic-ref"}):
		names := slices.DeleteFunc(slices.Clone(command[1:]), func(argument string) bool { return strings.HasPrefix(argument, "-") })
		return len(names) == 1 && !slices.Contains(command, "--delete") && !slices.Contains(command, "-d")
	case isOneOf(command, []string{"branch"}):
		return len(command) == 2 && command[1] == "--show-current"
	default:
		return false
	}
}
