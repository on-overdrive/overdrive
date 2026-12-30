package gitcommand

import (
	"context"
	"os"
	"strings"
)

// OperationUnderWay tells that git stopped in the middle of a rebase, a
// merge or a cherry-pick, which the agent may be resolving.
func OperationUnderWay(ctx context.Context, runner *Runner) bool {
	for _, marker := range []string{"rebase-merge", "rebase-apply", "MERGE_HEAD", "CHERRY_PICK_HEAD"} {
		path, err := runner.Run(ctx, "rev-parse", "--path-format=absolute", "--git-path", marker)
		if err != nil {
			continue
		}
		if _, err := os.Stat(strings.TrimSpace(path)); err == nil {
			return true
		}
	}
	return false
}

// ConflictingFiles lists the files a merge or a rebase stopped on.
func ConflictingFiles(ctx context.Context, runner *Runner) []string {
	output, err := runner.Run(ctx, "diff", "--name-only", "--diff-filter=U")
	files := []string{}
	if err != nil {
		return files
	}
	for line := range strings.SplitSeq(output, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			files = append(files, line)
		}
	}
	return files
}
