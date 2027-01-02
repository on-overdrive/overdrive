package cli

import (
	"slices"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
)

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
	report := current.flags.String("report", "", "")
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
	return operation.ports.Stages.Finish(task.ID, current.positional(0), *next, *report)
}

func (operation *commands) moveToStage(current *call) (any, error) {
	stage := current.flags.String("to", "", "")
	report := current.flags.String("report", "", "")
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
	byAgent := current.caller.TaskID != ""
	if !byAgent {
		if err := operation.askBeforeMove(current, task, *stage, *report); err != nil {
			return nil, err
		}
	}
	return operation.ports.Stages.Move(task.ID, *stage, *report, byAgent)
}

// askBeforeMove asks the user before a command that names no agent moves a task
// as they do, past the links and the merge an agent waits for. An agent hides who
// it is whether it works in a sandbox or not, so it asks always.
func (operation *commands) askBeforeMove(current *call, task domain.Task, stage string, report string) error {
	standing, err := operation.ports.Stages.Standing(task.ID)
	if err != nil {
		return err
	}
	position := slices.IndexFunc(standing.Stages, func(name string) bool {
		return strings.EqualFold(strings.TrimSpace(name), strings.TrimSpace(stage))
	})
	if position < 0 {
		return usage(current.name + ": the stages of this workflow are: " + strings.Join(standing.Stages, ", "))
	}
	if standing.Stages[position] == standing.Stage.Name {
		// It is there already.
		return nil
	}
	return operation.ask(current, Question{
		Action: actionStageMove, Subject: task.Title, ProjectID: task.ProjectID,
		Detail: standing.Stage.Name + " → " + standing.Stages[position] + "\n\n" + report,
	})
}

// findStagedTask leaves out the project folders, which go through no stage.
func (operation *commands) findStagedTask(current *call, reference string) (domain.Task, error) {
	task, err := operation.findTask(current, reference)
	if err == nil && task.IsMain() {
		return domain.Task{}, usage(current.name + ": only the tasks with a worktree of their own go through stages")
	}
	return task, err
}
