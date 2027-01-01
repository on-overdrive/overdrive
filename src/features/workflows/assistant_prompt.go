package workflows

import (
	"fmt"
	"regexp"
	"strings"
)

// maximumExchanges is how many of the last requests a follow-up comes with.
const maximumExchanges = 6

const improvementContext = `You help the user change a workflow of the factory of Overdrive, a desktop application where coding agents work on tasks, each in its own git worktree. A workflow is a graph of stages the tasks go through. Each stage is for an agent or for the user, and links tell which stages may follow. When a task arrives in a stage of an agent, the agent is given the instruction of the stage, does the work, then moves the task along the link whose condition fits.

The workflow is JSON:
- "stages": each has an "id" unique in the workflow, a short "name", an "icon", an "owner", an "entry", "final", an "instruction" and an "agent".
- "owner" is "agent" or "human". A human stage is where the user decides, such as a review or an approval.
- "entry" is what brings a task to the stage by itself: "created" for new tasks, "pullRequestOpened", "pullRequestMerged", or "manual" for nothing. Each one but "manual" belongs to one stage at most, and one stage must have "created".
- "final" is true for the stage where the work is over.
- "instruction" is what the agent of the stage is told, empty for the user. It can mention another stage with @ and its exact name. Say what to do, how to check it and where the task goes next.
- "agent" is who works there: "providerIdentifier", "model", "effort" and "mode", all empty for the agent of the task. Use only the values listed below.
- "checks", for a stage of an agent, is true to hold the task there until the checks of its project pass, such as its tests: use it where code is written. The user sets their command elsewhere.
- "latestBase", for a stage of an agent, is true to merge the latest base branch into the branch of the task before it leaves the stage, and before the checks, so they judge the work as it will be merged: use it with "checks".
- "freshSession" is true to start a new conversation each time a task arrives, so a reviewer does not read its own work: it then gets the report of the stage before.
- "testCases", for a stage of the user, is true to have a separate agent write the list of cases the user tries there by hand: use it where the user tests the work, not where they approve a plan.
- "maximumRounds" is how many times a task may come to the stage, or fail its checks, before the user takes over; 0 or left out for no limit.
- "icon" is one of code, show, plan, approval, flag, stage.
- "input" tells where the tasks come from: its "source" is manual, jira or linear.
- "links": each goes from "fromStageId" to "toStageId", with a "condition" in a few words such as "tests fail", empty for always. When several links leave a stage, give each a condition but the usual one. A link has "returns": true when it sends the work back from a stage with "checks" or "latestBase", as a review that found problems does: the task then goes there without the checks. Leave it out for any other link, also from a stage that fixes to the review that follows.`

const improvementRules = `Rules:
- Change only what the request needs. Keep the "id" of every stage that stays, even renamed: the tasks in it follow it.
- Do not remove a stage where there are tasks unless the user asks for it.
- Choose a mode marked dangerous only when the user asks for it in so many words.
- When the user asks to improve the workflow without saying how, look for what is missing or unclear: vague instructions, no test or review before the merge, no way back after a failure, dead ends. Make the few changes that matter most.
- Do not use any tool and do not touch any file: only answer.
- Write names, instructions and conditions in the language the workflow already uses. Write the explanation in the language of the request, in a few short sentences that tell what changed and why.

When you change the workflow, end with exactly one fenced code block holding the complete workflow as JSON, in the same format, with "overdriveWorkflow". When the user only asks a question, or when you need to ask one, give no code block.`

func improvementPrompt(request ImprovementRequest, options []AgentOption, occupied []string) (string, error) {
	current, err := encodeBlueprint(request.Workflow)
	if err != nil {
		return "", err
	}
	parts := []string{improvementContext, describeOptions(options), improvementRules}
	if len(occupied) > 0 {
		parts = append(parts, "Stages where there are tasks: "+strings.Join(occupied, ", ")+".")
	}
	exchanges := request.Exchanges
	if len(exchanges) > maximumExchanges {
		exchanges = exchanges[len(exchanges)-maximumExchanges:]
	}
	for _, exchange := range exchanges {
		parts = append(parts, "Earlier request:\n"+exchange.Question+"\n\nYour answer, already applied:\n"+exchange.Explanation)
	}
	parts = append(parts, "Current workflow:\n```json\n"+string(current)+"```", "Request:\n"+strings.TrimSpace(request.Question))
	return strings.Join(parts, "\n\n"), nil
}

func describeOptions(options []AgentOption) string {
	lines := []string{"Agents a stage can choose:"}
	for _, option := range options {
		modes := []string{}
		for _, mode := range option.Modes {
			name := mode.Identifier
			if mode.Dangerous {
				name += " (dangerous)"
			}
			modes = append(modes, name)
		}
		lines = append(lines, fmt.Sprintf("- %s; models such as: %s; efforts: %s; modes: %s", option.Identifier,
			listed(option.Models), listed(option.Efforts), listed(modes)))
	}
	return strings.Join(lines, "\n")
}

func listed(values []string) string {
	if len(values) == 0 {
		return "none"
	}
	return strings.Join(values, ", ")
}

// fencedBlock matches a fenced block, whose fence starts its own line.
var fencedBlock = regexp.MustCompile("(?ms)^```[^\n]*\n(.*?)^```[ \t]*$")

// separated gives the explanation of a reply and the workflow it ends with,
// empty when no block holds one.
func separated(reply string) (explanation string, content string) {
	reply = strings.TrimSpace(strings.ReplaceAll(reply, "\r\n", "\n"))
	blocks := fencedBlock.FindAllStringSubmatchIndex(reply, -1)
	for index := len(blocks) - 1; index >= 0; index-- {
		block := blocks[index]
		if written := reply[block[2]:block[3]]; strings.Contains(written, `"overdriveWorkflow"`) {
			return strings.TrimSpace(strings.TrimSpace(reply[:block[0]]) + "\n\n" + strings.TrimSpace(reply[block[1]:])), written
		}
	}
	return reply, ""
}
