// Package workflows keeps the workflows of the factory: the stages the tasks
// go through, for the agents or for the user, and the stage each task is in.
package workflows

import (
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Owner tells who does the work of a stage or of a task.
type Owner string

// Owners.
const (
	OwnerAgent Owner = "agent"
	OwnerHuman Owner = "human"
)

// Entry tells what brings a task the user did not place to a stage.
type Entry string

// Entries.
const (
	// EntryManual takes only the tasks the user puts there.
	EntryManual Entry = "manual"
	// EntryCreated takes the tasks from their creation.
	EntryCreated Entry = "created"
	// EntryPullRequestOpened takes the tasks whose pull request is open.
	EntryPullRequestOpened Entry = "pullRequestOpened"
	// EntryPullRequestMerged takes the tasks whose pull request is merged.
	EntryPullRequestMerged Entry = "pullRequestMerged"
)

// Stage is a step of a workflow, with its place on the graph.
type Stage struct {
	// ID is unique in the workflow.
	ID    string `json:"id"`
	Name  string `json:"name"`
	Icon  string `json:"icon"`
	Owner Owner  `json:"owner"`
	Entry Entry  `json:"entry"`
	// Final marks the stage where the work is over.
	Final bool `json:"final"`
	// Instruction is what an agent is told when a task arrives.
	// Mentions of other stages, such as “@Review”, are written with their name.
	Instruction string `json:"instruction"`
	// Agent is who works there, for a stage of the agents.
	Agent AgentChoice `json:"agent"`
	// Checks holds a task there until the checks of its project pass.
	Checks bool `json:"checks,omitempty"`
	// LatestBase merges the latest state of the base into the branch of a task
	// before it leaves, and before the checks.
	LatestBase bool `json:"latestBase,omitempty"`
	// FreshSession starts a new conversation each time a task arrives.
	FreshSession bool `json:"freshSession,omitempty"`
	// MaximumRounds is how many times a task may come there, or fail its checks,
	// before it goes to the user; zero for no limit.
	MaximumRounds int `json:"maximumRounds,omitempty"`
	// TestCases has an agent write what the user tests there, for a stage of
	// the user.
	TestCases bool `json:"testCases,omitempty"`
	X         int  `json:"x"`
	Y         int  `json:"y"`
}

// Link goes from a stage to one that may follow it.
type Link struct {
	FromStageID string `json:"fromStageId"`
	ToStageID   string `json:"toStageId"`
	// Condition tells when to follow the link; empty for always.
	Condition string `json:"condition"`
	// Returns marks a link that sends the work back: a stage whose checks must
	// pass lets it go there without them.
	Returns bool `json:"returns,omitempty"`
}

// Workflow is a graph of stages.
type Workflow struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Icon   string  `json:"icon"`
	Stages []Stage `json:"stages"`
	Links  []Link  `json:"links"`
	// Input is nil until the user changes it: the tasks are then made by hand.
	Input     *Input    `json:"input,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

// Placement is the stage the user put a task in.
type Placement struct {
	TaskID     string `json:"taskId"`
	WorkflowID string `json:"workflowId"`
	StageID    string `json:"stageId"`
	// Owner is who the user gave the task to; empty for the owner of the stage.
	Owner Owner `json:"owner"`
}

func (workflow Workflow) validate() error {
	if strings.TrimSpace(workflow.Name) == "" {
		return invalid("give the workflow a name")
	}
	if len(workflow.Stages) == 0 {
		return invalid("a workflow needs at least one stage")
	}
	if workflow.Input != nil && !workflow.Input.Source.valid() {
		return invalid("unknown source of the tasks")
	}
	seen := map[string]bool{}
	for _, stage := range workflow.Stages {
		switch {
		case stage.ID == "" || seen[stage.ID]:
			return invalid("each stage needs its own identifier")
		case strings.TrimSpace(stage.Name) == "":
			return invalid("give each stage a name")
		case stage.Owner != OwnerAgent && stage.Owner != OwnerHuman:
			return invalid("a stage is for an agent or for a human")
		case stage.MaximumRounds < 0:
			return invalid("the rounds of a stage are a number from zero")
		case !stage.Entry.valid():
			return invalid("unknown way to enter a stage")
		}
		seen[stage.ID] = true
	}
	for _, link := range workflow.Links {
		if !seen[link.FromStageID] || !seen[link.ToStageID] {
			return invalid("a link goes from one stage of the workflow to another")
		}
	}
	return nil
}

func (entry Entry) valid() bool {
	switch entry {
	case EntryManual, EntryCreated, EntryPullRequestOpened, EntryPullRequestMerged:
		return true
	default:
		return false
	}
}

func invalid(message string) error {
	return failures.New(failures.KindInvalidInput, message)
}
