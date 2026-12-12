package worktrees

import (
	"context"
	"os"
	"strings"

	"github.com/overdrive-app/overdrive/src/shared/gitcommand"
)

// maximumListedFiles bounds the uncommitted files named in a warning.
const maximumListedFiles = 5

// RemovalRisks is what removing a worktree, and maybe its branch, would lose.
type RemovalRisks struct {
	// UncommittedFiles counts changed and new files, the shared files copied
	// at creation aside; FirstUncommittedFiles names a few of them.
	UncommittedFiles      int
	FirstUncommittedFiles []string
	// UnpushedCommits counts the commits of the branch on no remote branch.
	UnpushedCommits int
	// LostCommits counts the commits neither merged in the base branch, even
	// by a squash or a rebase, nor on a remote: deleting the branch loses them.
	LostCommits int
}

// RemovalRisks tells what removing the worktree of a request would lose,
// before anything is removed.
func (manager *Manager) RemovalRisks(ctx context.Context, request RemoveRequest) RemovalRisks {
	risks := RemovalRisks{FirstUncommittedFiles: []string{}}
	if _, err := os.Stat(request.WorktreePath); err == nil {
		for _, path := range uncommittedFiles(ctx, request.WorktreePath, request.SharedFiles) {
			if len(risks.FirstUncommittedFiles) < maximumListedFiles {
				risks.FirstUncommittedFiles = append(risks.FirstUncommittedFiles, path)
			}
			risks.UncommittedFiles++
		}
	}
	runner := gitcommand.NewRunner(request.RepositoryPath)
	if request.Branch == "" || !localBranchExists(ctx, runner, request.Branch) {
		return risks
	}
	risks.UnpushedCommits = commitCount(ctx, runner, request.Branch, "--not", "--remotes")
	if request.BaseBranch != "" && revisionExists(ctx, runner, request.BaseBranch) {
		risks.LostCommits, _ = countLostCommits(ctx, runner, request.BaseBranch, request.Branch)
	}
	return risks
}

// uncommittedFiles lists the changed and new files of a worktree, except the
// shared files copied into it.
func uncommittedFiles(ctx context.Context, worktreePath string, sharedFiles []string) []string {
	output, err := gitcommand.NewRunner(worktreePath).Run(ctx, "-c", "core.quotePath=false", "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return nil
	}
	var paths []string
	entries := strings.Split(output, "\x00")
	for index := 0; index < len(entries); index++ {
		entry := entries[index]
		if len(entry) < 4 {
			continue
		}
		status, path := entry[:2], entry[3:]
		// A rename is followed by its former path, which is no other change.
		if status[0] == 'R' || status[0] == 'C' {
			index++
		}
		if status == "??" && isSharedFile(path, sharedFiles) {
			continue
		}
		paths = append(paths, path)
	}
	return paths
}

// commitCount counts commits, or gives zero when git cannot tell.
func commitCount(ctx context.Context, runner *gitcommand.Runner, arguments ...string) int {
	count, _ := countCommits(ctx, runner, arguments...)
	return count
}
