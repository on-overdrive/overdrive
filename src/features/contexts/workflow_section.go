package contexts

import (
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
)

// workflowSection tells the agent the stage of its task, and to move the task
// on by itself.
func workflowSection(standing domain.WorkflowStanding) string {
	lines := []string{
		"## Workflow of the task",
		"The user follows this task in the workflow “" + standing.Workflow + "”: " + strings.Join(standing.Stages, ", ") + ".",
	}
	stage := standing.Stage
	switch {
	case stage.Final:
		lines = append(lines, "It is in the stage “"+stage.Name+"”, where the work is over.")
	case stage.ForUser:
		lines = append(lines, "It is in the stage “"+stage.Name+"”, which is for the user: they move the task on themselves.")
	default:
		lines = append(lines, "It starts in the stage “"+stage.Name+"”, which is yours.")
	}
	if stage.Instruction != "" && !stage.Final && !stage.ForUser {
		lines = append(lines, "Instruction of this stage: "+stage.Instruction)
	}
	if len(standing.Next) > 0 {
		next := make([]string, len(standing.Next))
		for index, candidate := range standing.Next {
			next[index] = "- " + describedStage(candidate)
		}
		lines = append(lines, "Stages that may follow:\n\n"+strings.Join(next, "\n"))
	}
	return strings.Join(append(lines, workflowAdvice), "\n\n")
}

func describedStage(stage domain.WorkflowStage) string {
	description := "“" + stage.Name + "”"
	switch {
	case stage.Final:
		description += ", the end"
	case stage.ForUser:
		description += ", for the user"
	default:
		description += ", for you"
	}
	if stage.Condition != "" {
		description += ", when: " + stage.Condition
	}
	return description
}

const workflowAdvice = "Move the task on yourself: nobody else does. " +
	"As soon as the work of a stage that is yours is done, before you end your turn, call the `stage_finish` tool of the `overdrive` MCP server " +
	"with the name of that stage or, without the tool, run `\"$OVERDRIVE_CLI\" stage finish \"<stage>\"`. " +
	"Name the next stage when several may follow. The answer tells the new stage and what to do there: go on with it in the same turn when it is yours. " +
	"Give it a `report` of what you did, what you found and what is left, for whoever works in the next stage: they may not see this conversation. " +
	"When the answer says that the checks of the project run first, end your turn without changing any file: you are told if they fail. " +
	"Do not finish a stage while its work is incomplete, or while you need an answer of the user: ask them and end your turn. " +
	"When the user asks for changes while the task is in a stage of theirs or at the end, take it back to your stage with `stage_move` first, with what they ask in its `report`, " +
	"make the changes, then finish that stage again. " +
	"The task may have moved since you started: `stage_show` tells where it is. " +
	"`stage_move` moves another task, such as one you started, and `task_list`, `task_create` and `task_send` list, create and write to tasks."
