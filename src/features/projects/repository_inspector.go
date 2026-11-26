package projects

import (
	"context"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

const fallbackBaseBranch = "main"

// repositoryRoot returns the top level directory of the repository holding
// the path.
func repositoryRoot(ctx context.Context, path string) (string, error) {
	output, err := gitcommand.NewRunner(path).Run(ctx, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", failures.Wrap(failures.KindInvalidInput, path+" is not inside a git repository", err)
	}
	return strings.TrimSpace(output), nil
}

// detectBaseBranch returns the branch new tasks start from: the default
// branch of origin when known, otherwise the current branch.
func detectBaseBranch(ctx context.Context, repositoryPath string) string {
	runner := gitcommand.NewRunner(repositoryPath)

	if output, err := runner.Run(ctx, "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD"); err == nil {
		if branch := strings.TrimPrefix(strings.TrimSpace(output), "origin/"); branch != "" {
			return branch
		}
	}
	if output, err := runner.Run(ctx, "branch", "--show-current"); err == nil {
		if branch := strings.TrimSpace(output); branch != "" {
			return branch
		}
	}
	return fallbackBaseBranch
}
