package cli

import "github.com/overdrive-app/overdrive/src/shared/failures"

// namedWorktreeState is the state of a worktree, with the task it belongs to.
type namedWorktreeState struct {
	TaskID string `json:"taskId"`
	Title  string `json:"title"`
	Branch string `json:"branch"`
	Path   string `json:"path"`
	WorktreeState
}

func (operation *commands) showWorktreeState(current *call) (any, error) {
	if err := current.parse(1); err != nil {
		return nil, err
	}
	task, err := operation.findTask(current, current.positional(0))
	if err != nil {
		return nil, err
	}
	if task.IsMain() {
		return nil, failures.New(failures.KindInvalidInput, "this task works in the folder of the project, not in a worktree: use git there")
	}
	state, err := operation.ports.Tasks.WorktreeState(task.ID)
	if err != nil {
		return nil, err
	}
	return namedWorktreeState{
		TaskID: task.ID, Title: task.Title, Branch: task.Branch, Path: task.WorktreePath, WorktreeState: state,
	}, nil
}

func (operation *commands) restoreWorktree(current *call) (any, error) {
	if err := current.parse(1); err != nil {
		return nil, err
	}
	task, err := operation.findTask(current, current.positional(0))
	if err != nil {
		return nil, err
	}
	return done{OK: true}, operation.ports.Tasks.RestoreWorktree(task.ID)
}
