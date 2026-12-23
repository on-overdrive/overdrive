package workflows

import (
	"log/slog"
	"strings"
)

// Characters that start a command for the agent itself, which takes nothing more.
const commandPrefixes = "/!"

// changes is the way back of a task whose user asks for changes.
type changes struct {
	// stage is where the agent makes them.
	stage Stage
	// next is where the task goes once they are made.
	next Stage
}

// changesFrom returns where a task goes back to for changes: from a stage of
// the user, the stage of the agent that leads to it and that a link returns
// to; from the end, that of the stage before.
func (current place) changesFrom() (changes, bool) {
	if current.stage.Final {
		for _, link := range current.workflow.Links {
			before, found := current.workflow.stage(link.FromStageID)
			if link.ToStageID != current.stage.ID || !found || before.Final {
				continue
			}
			if before.Owner == OwnerAgent {
				return changes{stage: before, next: current.stage}, true
			}
			if back, found := current.workflow.returnFrom(before); found {
				return back, true
			}
		}
		return changes{}, false
	}
	if !current.forUser() {
		return changes{}, false
	}
	return current.workflow.returnFrom(current.stage)
}

func (workflow Workflow) returnFrom(stage Stage) (changes, bool) {
	for _, link := range workflow.Links {
		target, found := workflow.stage(link.ToStageID)
		if link.FromStageID == stage.ID && found && target.Owner == OwnerAgent && !target.Final &&
			workflow.links(target.ID, stage.ID) {
			return changes{stage: target, next: stage}, true
		}
	}
	return changes{}, false
}

func (workflow Workflow) links(fromID string, toID string) bool {
	for _, link := range workflow.Links {
		if link.FromStageID == fromID && link.ToStageID == toID {
			return true
		}
	}
	return false
}

// withWayBack adds to a message of the user, for a task the agent handed
// over, how to take it back: only the agent can tell a change from a question.
func (service *Service) withWayBack(instruction Instruction) string {
	if strings.ContainsRune(commandPrefixes, rune(instruction.Message[0])) {
		return instruction.Message
	}
	current, found, err := locate(service.repository, instruction.TaskID)
	if err != nil {
		slog.Warn("finding the stage of a task", "task", instruction.TaskID, "error", err)
	}
	if err != nil || !found {
		return instruction.Message
	}
	back, found := current.changesFrom()
	if !found {
		return instruction.Message
	}
	return instruction.Message + "\n\nThe task is in the stage “" + current.stage.Name + "” of its workflow. " +
		"If this message asks for changes, first take the task back to “" + back.stage.Name + "” with the `stage_move` tool " +
		"(or run `\"$OVERDRIVE_CLI\" stage move --to \"" + back.stage.Name + "\"`), make them, " +
		"then finish that stage with `stage_finish`, with “" + back.next.Name + "” as the next stage. " +
		"If it asks for no change, leave the task where it is."
}
