package workflows

import (
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// States of a pull request that bring a task to a stage.
const (
	pullRequestOpen   = "open"
	pullRequestMerged = "merged"
)

// place is where a task is: the stage it was put in, else the one its pull
// request leads to in the first workflow.
type place struct {
	taskID   string
	workflow Workflow
	stage    Stage
	// owner is who the task is for there.
	owner Owner
}

// locate returns where a task is, and whether there is a workflow at all.
func locate(repository *Repository, taskID string) (place, bool, error) {
	workflows, err := repository.List()
	if err != nil || len(workflows) == 0 {
		return place{}, false, err
	}
	placement, placed, err := repository.placementOf(taskID)
	if err != nil {
		return place{}, false, err
	}
	state, _, err := repository.pullRequestState(taskID)
	if err != nil {
		return place{}, false, err
	}
	found := place{taskID: taskID, workflow: workflows[0]}
	for _, workflow := range workflows {
		if placed && workflow.ID == placement.WorkflowID {
			found.workflow = workflow
			found.owner = placement.Owner
		}
	}
	stage, exists := found.workflow.stage(placement.StageID)
	if !placed || !exists {
		stage = found.workflow.entryStage(state)
	}
	found.stage = stage
	if found.owner == "" {
		found.owner = stage.Owner
	}
	return found, true, nil
}

func (workflow Workflow) stage(id string) (Stage, bool) {
	for _, stage := range workflow.Stages {
		if stage.ID == id {
			return stage, true
		}
	}
	return Stage{}, false
}

func (workflow Workflow) entering(entry Entry) (Stage, bool) {
	for _, stage := range workflow.Stages {
		if stage.Entry == entry {
			return stage, true
		}
	}
	return Stage{}, false
}

// pullRequestStage is the stage that takes the tasks whose pull request is in
// this state.
func (workflow Workflow) pullRequestStage(state string) (Stage, bool) {
	switch state {
	case pullRequestOpen:
		return workflow.entering(EntryPullRequestOpened)
	case pullRequestMerged:
		return workflow.entering(EntryPullRequestMerged)
	default:
		return Stage{}, false
	}
}

func (workflow Workflow) entryStage(pullRequestState string) Stage {
	if stage, found := workflow.pullRequestStage(pullRequestState); found {
		return stage
	}
	if stage, found := workflow.entering(EntryCreated); found {
		return stage
	}
	return workflow.Stages[0]
}

// following is a stage a link leads to.
type following struct {
	stage     Stage
	condition string
}

func (current place) next() []following {
	next := []following{}
	for _, link := range current.workflow.Links {
		if link.FromStageID != current.stage.ID {
			continue
		}
		if stage, found := current.workflow.stage(link.ToStageID); found {
			next = append(next, following{stage: stage, condition: link.Condition})
		}
	}
	return next
}

func (current place) standing() domain.WorkflowStanding {
	standing := domain.WorkflowStanding{
		TaskID:   current.taskID,
		Workflow: current.workflow.Name,
		Stage:    current.workflow.described(current.stage, ""),
		Next:     []domain.WorkflowStage{},
		Stages:   []string{},
	}
	standing.Stage.ForUser = current.forUser()
	for _, next := range current.next() {
		standing.Next = append(standing.Next, current.workflow.described(next.stage, next.condition))
	}
	for _, stage := range current.workflow.Stages {
		standing.Stages = append(standing.Stages, stage.Name)
	}
	return standing
}

func (current place) forUser() bool {
	return current.owner == OwnerHuman && !current.stage.Final
}

func (workflow Workflow) described(stage Stage, condition string) domain.WorkflowStage {
	return domain.WorkflowStage{
		Name:        stage.Name,
		ForUser:     stage.Owner == OwnerHuman && !stage.Final,
		Final:       stage.Final,
		Instruction: workflow.withStageNames(strings.TrimSpace(stage.Instruction)),
		Condition:   condition,
	}
}

// StandingOf tells where a task is in its workflow; nil without a workflow,
// or while the factory is off.
func StandingOf(repository *Repository, settings Settings, taskID string) (*domain.WorkflowStanding, error) {
	if !IsEnabled(settings) {
		return nil, nil
	}
	current, found, err := locate(repository, taskID)
	if err != nil || !found {
		return nil, err
	}
	standing := current.standing()
	return &standing, nil
}

// Standing is StandingOf for the commands of the agents. It is a package
// function, as those that move tasks, so it does not cross the Wails bridge.
func Standing(service *Service, taskID string) (domain.WorkflowStanding, error) {
	current, err := service.located(taskID)
	if err != nil {
		return domain.WorkflowStanding{}, err
	}
	return current.standing(), nil
}

// locate is the function of this name, for a factory that may be off.
func (service *Service) locate(taskID string) (place, bool, error) {
	if !service.Enabled() {
		return place{}, false, nil
	}
	return locate(service.repository, taskID)
}

func (service *Service) located(taskID string) (place, error) {
	if !service.Enabled() {
		return place{}, conflict("the user turned the factory off: tasks have no stage")
	}
	current, found, err := locate(service.repository, taskID)
	if err == nil && !found {
		err = failures.New(failures.KindNotFound, "the user has no workflow: tasks have no stage")
	}
	return current, err
}
