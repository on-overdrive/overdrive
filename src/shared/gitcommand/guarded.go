package gitcommand

import (
	"context"
	"slices"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// movingCommands bring other commits to a checkout. The last argument says
// which.
var movingCommands = []string{"checkout", "cherry-pick", "merge", "rebase", "revert", "switch"}

const (
	autostashOption = "--autostash"
	// endOfRevisions comes before the files a command is limited to.
	endOfRevisions = "--"
)

// checkGuarded refuses a command that would change the files the sandbox keeps
// from changing. Stopped by the sandbox, it would leave its work half done.
func (protection *protection) checkGuarded(ctx context.Context, runner *Runner, command []string) error {
	// On Windows the sandbox does not keep them.
	if !linksFiles || len(protection.Guarded) == 0 || !isOneOf(command, movingCommands) || slices.Contains(command, endOfRevisions) {
		return nil
	}
	looking := guardedChanges{runner: NewRunner(runner.workingDirectory), patterns: guardedPatterns(protection.Guarded)}
	target := looking.line(ctx, "rev-parse", "--verify", "--quiet", "--end-of-options", command[len(command)-1]+"^{commit}")
	if target == "" {
		// Nothing to bring, as when one is undone, or nothing git knows.
		return nil
	}
	paths := looking.by(ctx, command[0], target)
	if slices.Contains(command, autostashOption) {
		paths = append(paths, looking.names(ctx, "diff", "--name-only", "-z", "HEAD")...)
	}
	if len(paths) == 0 {
		return nil
	}
	slices.Sort(paths)
	return failures.New(failures.KindDenied, "this "+command[0]+" changes "+strings.Join(slices.Compact(paths), ", ")+
		", which can make an agent run programs: do that "+command[0]+" in a terminal")
}

type guardedChanges struct {
	runner   *Runner
	patterns []string
}

// by lists the guarded files a command would write. What cannot be told is left
// to the sandbox.
func (changes guardedChanges) by(ctx context.Context, command string, target string) []string {
	switch command {
	case "cherry-pick", "revert":
		return changes.names(ctx, "diff", "--name-only", "-z", target+"^", target)
	case "merge":
		// The conflicts are for git to tell. Older than 2.38, it cannot say.
		if tree := changes.line(ctx, "merge-tree", "--write-tree", "HEAD", target); tree != "" {
			return changes.names(ctx, "diff", "--name-only", "-z", "HEAD", tree)
		}
		return changes.names(ctx, "diff", "--name-only", "-z", "HEAD..."+target)
	case "rebase":
		if changes.line(ctx, "merge-base", "HEAD", target) == target {
			// The branch is there already.
			return nil
		}
		// It goes to the target first, then through each commit of the branch.
		return append(changes.names(ctx, "diff", "--name-only", "-z", "HEAD", target),
			changes.names(ctx, "log", "--format=", "--name-only", "-z", target+"..HEAD")...)
	default:
		return changes.names(ctx, "diff", "--name-only", "-z", "HEAD", target)
	}
}

func (changes guardedChanges) names(ctx context.Context, arguments ...string) []string {
	output, err := changes.runner.Run(ctx, slices.Concat(arguments, []string{endOfRevisions}, changes.patterns)...)
	if err != nil {
		return nil
	}
	return slices.DeleteFunc(strings.Split(output, "\x00"), func(name string) bool { return strings.TrimSpace(name) == "" })
}

// line returns the first line, which git prints for conflicts too.
func (changes guardedChanges) line(ctx context.Context, arguments ...string) string {
	output, _ := changes.runner.Run(ctx, arguments...)
	line, _, _ := strings.Cut(output, "\n")
	return strings.TrimSpace(line)
}
