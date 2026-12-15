package files

// Worktrees finds the folder of a task's workspace.
type Worktrees interface {
	WorktreePath(taskID string) (string, error)
}
