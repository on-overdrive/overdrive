package cli

import "github.com/overdrive-app/overdrive/src/domain"

func (operation *commands) showStage(current *call) (any, error) {
	if err := current.parse(1); err != nil {
		return nil, err
	}
	task, err := operation.findStagedTask(current, current.positional(0))
	if err != nil {
		return nil, err
	}
	return operation.ports.Stages.Standing(task.ID)
}

// finishStage moves the task of the agent running the command on.
func (operation *commands) finishStage(current *call) (any, error) {
	next := current.flags.String("next", "", "")
	if err := current.parse(1); err != nil {
		return nil, err
	}
	if current.positional(0) == "" {
		return nil, usage(current.name + ": name the stage whose work is done")
	}
	task, err := operation.findStagedTask(current, "")
	if err != nil {
		return nil, err
	}
	return operation.ports.Stages.Finish(task.ID, current.positional(0), *next)
}

func (operation *commands) moveToStage(current *call) (any, error) {
	stage := current.flags.String("to", "", "")
	if err := current.parse(1); err != nil {
		return nil, err
	}
	if *stage == "" {
		return nil, usage(current.name + ": name the stage with --to")
	}
	task, err := operation.findStagedTask(current, current.positional(0))
	if err != nil {
		return nil, err
	}
	return operation.ports.Stages.Move(task.ID, *stage, current.invocation.TaskID != "")
}

// findStagedTask leaves out the project folders, which go through no stage.
func (operation *commands) findStagedTask(current *call, reference string) (domain.Task, error) {
	task, err := operation.findTask(current, reference)
	if err == nil && task.IsMain() {
		return domain.Task{}, usage(current.name + ": only the tasks with a worktree of their own go through stages")
	}
	return task, err
}
