package worktrees

import "strings"

// parseWorktreeList reads the output of `git worktree list --porcelain`,
// where entries are separated by blank lines.
func parseWorktreeList(output string) []ListedWorktree {
	worktrees := []ListedWorktree{}
	var current *ListedWorktree

	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "" {
			if current != nil {
				worktrees = append(worktrees, *current)
				current = nil
			}
			continue
		}

		key, value, _ := strings.Cut(line, " ")
		if key == "worktree" {
			if current != nil {
				worktrees = append(worktrees, *current)
			}
			current = &ListedWorktree{Path: value}
			continue
		}
		if current == nil {
			continue
		}
		switch key {
		case "HEAD":
			current.Head = value
		case "branch":
			current.Branch = strings.TrimPrefix(value, "refs/heads/")
		case "bare":
			current.Bare = true
		case "detached":
			current.Detached = true
		case "locked":
			current.Locked = true
		case "prunable":
			current.Prunable = true
		}
	}
	if current != nil {
		worktrees = append(worktrees, *current)
	}
	return worktrees
}
