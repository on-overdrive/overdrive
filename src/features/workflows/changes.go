package workflows

import "strings"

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
// the user, an earlier stage of the agent; from the end, that of the stage
// before.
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
	// A task that came back too often waits for the user to move it.
	if !current.forUser() || current.stopped {
		return changes{}, false
	}
	return current.workflow.returnFrom(current.stage)
}

// returnFrom prefers the earlier stage a link leads back to. Without one, it
// takes the closest stage of an agent before, or the one that stage itself
// sends the work back to, as an agent that reviews does.
func (workflow Workflow) returnFrom(stage Stage) (changes, bool) {
	target, found := workflow.linkedBack(stage)
	if !found {
		if target, found = workflow.closestBefore(stage); !found {
			return changes{}, false
		}
		if maker, found := workflow.linkedBack(target); found {
			target = maker
		}
	}
	return changes{stage: target, next: workflow.stepTowards(target, stage)}, true
}

// linkedBack is the earlier stage of an agent that a link of a stage leads to.
func (workflow Workflow) linkedBack(stage Stage) (Stage, bool) {
	earlier := workflow.before(stage)
	for _, target := range workflow.after(stage.ID) {
		if earlier[target.ID] && target.Owner == OwnerAgent && !target.Final {
			return target, true
		}
	}
	return Stage{}, false
}

// before holds the stages a new task can go through without this one: a stage
// that only this one leads to comes after, even with a link that returns. For
// a stage new tasks never reach, it holds those that lead to it.
func (workflow Workflow) before(stage Stage) map[string]bool {
	entry := workflow.entryStage("").ID
	if workflow.reached(entry, "")[stage.ID] {
		return workflow.reached(entry, stage.ID)
	}
	earlier := map[string]bool{}
	for _, candidate := range workflow.Stages {
		if candidate.ID != stage.ID && workflow.reached(candidate.ID, "")[stage.ID] {
			earlier[candidate.ID] = true
		}
	}
	return earlier
}

// reached holds the stages the links lead to from one, itself included,
// without going through the one to avoid.
func (workflow Workflow) reached(fromID string, avoidedID string) map[string]bool {
	reached := map[string]bool{}
	waiting := []string{fromID}
	for len(waiting) > 0 {
		visited := waiting[0]
		waiting = waiting[1:]
		if visited == avoidedID || reached[visited] {
			continue
		}
		reached[visited] = true
		for _, next := range workflow.after(visited) {
			waiting = append(waiting, next.ID)
		}
	}
	return reached
}

func (workflow Workflow) closestBefore(stage Stage) (Stage, bool) {
	earlier := workflow.before(stage)
	seen := map[string]bool{stage.ID: true}
	waiting := []string{stage.ID}
	for len(waiting) > 0 {
		for _, link := range workflow.Links {
			before, found := workflow.stage(link.FromStageID)
			if link.ToStageID != waiting[0] || !found || !earlier[before.ID] || seen[before.ID] {
				continue
			}
			if before.Owner == OwnerAgent && !before.Final {
				return before, true
			}
			seen[before.ID] = true
			waiting = append(waiting, before.ID)
		}
		waiting = waiting[1:]
	}
	return Stage{}, false
}

// stepTowards is the stage that follows one on the shortest way to another.
func (workflow Workflow) stepTowards(from Stage, to Stage) Stage {
	type way struct{ first, last Stage }
	seen := map[string]bool{from.ID: true}
	ways := []way{}
	for _, next := range workflow.after(from.ID) {
		ways = append(ways, way{first: next, last: next})
	}
	for len(ways) > 0 {
		shortest := ways[0]
		ways = ways[1:]
		if shortest.last.ID == to.ID {
			return shortest.first
		}
		if seen[shortest.last.ID] {
			continue
		}
		seen[shortest.last.ID] = true
		for _, next := range workflow.after(shortest.last.ID) {
			ways = append(ways, way{first: shortest.first, last: next})
		}
	}
	return to
}

// after returns the stages the links of a stage lead to.
func (workflow Workflow) after(stageID string) []Stage {
	stages := []Stage{}
	for _, link := range workflow.Links {
		if stage, found := workflow.stage(link.ToStageID); found && link.FromStageID == stageID {
			stages = append(stages, stage)
		}
	}
	return stages
}

// withWayBack adds to a message of the user, for a task the agent handed
// over, how to take it back: only the agent can tell a change from a question.
func (current place) withWayBack(message string) string {
	back, found := current.changesFrom()
	if !found {
		return message
	}
	return message + "\n\nThe task is in the stage “" + current.stage.Name + "” of its workflow. " +
		"If this message asks for changes, first take the task back to “" + back.stage.Name + "” with the `stage_move` tool " +
		"(or run `\"$OVERDRIVE_CLI\" stage move --to \"" + back.stage.Name + "\"`), with what the message asks in `report`, make them, " +
		"then finish that stage with `stage_finish`, with “" + back.next.Name + "” as the next stage. " +
		"If it asks for no change, leave the task where it is."
}

// isCommand reports whether a message is a command of the agent itself, such
// as /model, which takes nothing more.
func isCommand(message string) bool {
	return strings.ContainsRune(commandPrefixes, rune(message[0]))
}
