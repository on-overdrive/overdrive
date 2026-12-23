package workflows

import (
	"log/slog"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// Finish moves a task on once its agent ends the work of a stage, named so
// that a task moved meanwhile does not skip one. The next stage is required
// when several may follow. The instruction of the next stage comes back to
// the agent, which goes on with it.
func Finish(service *Service, taskID string, finished string, next string) (domain.WorkflowStanding, error) {
	service.moving.Lock()
	defer service.moving.Unlock()
	current, err := service.located(taskID)
	if err != nil {
		return domain.WorkflowStanding{}, err
	}
	if !sameName(current.stage, finished) {
		return domain.WorkflowStanding{}, conflict("the task is in the stage " + current.stage.Name + ", not in " + finished)
	}
	target, err := current.follow(next)
	if err != nil {
		return domain.WorkflowStanding{}, err
	}
	moved, err := service.moveTo(current, target)
	if err != nil {
		return domain.WorkflowStanding{}, err
	}
	standing := moved.standing()
	changes, err := service.changesAgent(moved)
	if err != nil {
		slog.Warn("finding the agent of a stage", "task", taskID, "error", err)
	}
	if !changes {
		service.announce(moved, "")
		standing.Advice = adviceIn(moved)
		return standing, nil
	}
	service.passOn(moved, moved.arrivalMessage())
	return leavingWork(standing), nil
}

// Move puts a task in a stage by name, and gives the instruction of the stage
// to its agent. An agent follows the links and leaves alone the stages of the
// user, who does what they like, except to take a task back for changes.
func Move(service *Service, taskID string, stageName string, byAgent bool) (domain.WorkflowStanding, error) {
	service.moving.Lock()
	defer service.moving.Unlock()
	current, err := service.located(taskID)
	if err != nil {
		return domain.WorkflowStanding{}, err
	}
	target, err := current.named(stageName, byAgent)
	if err != nil {
		return domain.WorkflowStanding{}, err
	}
	if target.ID == current.stage.ID {
		return current.standing(), nil
	}
	back, takenBack := current.changesFrom()
	takenBack = takenBack && back.stage.ID == target.ID
	moved, err := service.moveTo(current, target)
	if err != nil {
		return domain.WorkflowStanding{}, err
	}
	standing := moved.standing()
	if byAgent && takenBack {
		// What to do is what the user just asked, not the instruction of the stage.
		if changes, err := service.changesAgent(moved); err == nil && changes {
			service.passOn(moved, "The user asked for changes to this task in their last message to the previous agent: "+
				"make them, then finish the stage “"+moved.stage.Name+"” with “"+back.next.Name+"” as the next stage.")
			return leavingWork(standing), nil
		}
		service.announce(moved, "")
		standing.Advice = "Make the changes the user asked for, then finish this stage with “" + back.next.Name + "” as the next stage."
		return standing, nil
	}
	if problem := service.instructArrival(moved); problem != "" {
		standing.Advice = "Its agent did not get the instruction of the stage: " + problem
	}
	return standing, nil
}

// ObservePullRequest moves a task when its pull request opens or is merged.
// The first state read only tells where things stand: a workflow added over
// open pull requests moves nothing.
func ObservePullRequest(service *Service, taskID string, state string) error {
	service.moving.Lock()
	defer service.moving.Unlock()
	known, seen, err := service.repository.pullRequestState(taskID)
	if err != nil || (seen && (state == known || state == "")) {
		return err
	}
	current, found, err := locate(service.repository, taskID)
	if err != nil {
		return err
	}
	if err := service.repository.savePullRequestState(taskID, state); err != nil {
		return err
	}
	if !seen || !found || current.stage.Final {
		return nil
	}
	target, found := current.workflow.pullRequestStage(state)
	if !found || target.ID == current.stage.ID {
		return nil
	}
	moved, err := service.moveTo(current, target)
	if err != nil {
		return err
	}
	service.instructArrival(moved)
	return nil
}

func (service *Service) moveTo(current place, target Stage) (place, error) {
	current.stage, current.owner = target, target.Owner
	return current, service.repository.Place(Placement{
		TaskID: current.taskID, WorkflowID: current.workflow.ID, StageID: target.ID,
	})
}

// instructArrival gives its instruction to the agent of a task that arrived
// in a stage, and returns why it could not.
func (service *Service) instructArrival(arrived place) string {
	if strings.TrimSpace(arrived.stage.Instruction) == "" || arrived.stage.Final || arrived.forUser() {
		service.announce(arrived, "")
		return ""
	}
	return service.passOn(arrived, arrived.arrivalMessage())
}

// passOn gives a message nobody sends by hand to the agent of the stage a
// task arrived in, and returns why it could not.
func (service *Service) passOn(arrived place, message string) string {
	problem := ""
	if err := service.deliver(arrived, Instruction{TaskID: arrived.taskID, Message: message}, true); err != nil {
		slog.Warn("giving the instruction of a stage", "task", arrived.taskID, "error", err)
		problem = err.Error()
	}
	service.announce(arrived, problem)
	return problem
}

func (arrived place) arrivalMessage() string {
	instruction := strings.TrimSpace(arrived.stage.Instruction)
	if instruction == "" {
		instruction = "Go on with the work of this stage, then finish it."
	}
	return "The task is now in the stage “" + arrived.stage.Name + "” of its workflow. " + arrived.workflow.withStageNames(instruction)
}

// leavingWork tells an agent that another one, or itself set up another way,
// does the work of the stage the task arrived in.
func leavingWork(standing domain.WorkflowStanding) domain.WorkflowStanding {
	standing.Stage.Instruction = ""
	standing.Advice = "Do not start the work of this stage: its own agent takes over as soon as your turn ends. " +
		"End your turn now, with a short summary of what you did and what it should know."
	return standing
}

func (service *Service) announce(arrived place, problem string) {
	if service.publisher != nil {
		service.publisher.Publish(domain.EventWorkflowTaskMoved, domain.WorkflowTaskMovedEvent{
			TaskID: arrived.taskID, Stage: arrived.stage.Name, Problem: problem,
		})
	}
}

// follow returns the stage an agent goes to from here: the one named, or else
// the only one there is.
func (current place) follow(name string) (Stage, error) {
	if current.forUser() {
		return Stage{}, conflict("the stage " + current.stage.Name + " is for the user, who ends it: end your turn")
	}
	next := current.next()
	if name == "" && len(next) == 1 {
		return next[0].stage, nil
	}
	choices := []string{}
	for _, candidate := range next {
		if sameName(candidate.stage, name) {
			return candidate.stage, nil
		}
		choice := candidate.stage.Name
		if candidate.condition != "" {
			choice += " (" + candidate.condition + ")"
		}
		choices = append(choices, choice)
	}
	if len(choices) == 0 {
		return Stage{}, conflict("no stage follows " + current.stage.Name)
	}
	return Stage{}, invalid("name the stage that follows " + current.stage.Name + ": " + strings.Join(choices, ", "))
}

func (current place) named(name string, byAgent bool) (Stage, error) {
	if byAgent {
		if strings.TrimSpace(name) == "" {
			return Stage{}, invalid("name the stage to move the task to")
		}
		if back, found := current.changesFrom(); found && sameName(back.stage, name) {
			return back.stage, nil
		}
		return current.follow(name)
	}
	names := []string{}
	for _, stage := range current.workflow.Stages {
		if sameName(stage, name) {
			return stage, nil
		}
		names = append(names, stage.Name)
	}
	return Stage{}, invalid("the stages of this workflow are: " + strings.Join(names, ", "))
}

func adviceIn(arrived place) string {
	switch {
	case arrived.stage.Final:
		return "The work of this task is over: end your turn."
	case arrived.forUser():
		return "The user takes over: end your turn with a short summary of what you did."
	case strings.TrimSpace(arrived.stage.Instruction) == "":
		return "Go on with the work of this stage, then finish it too."
	default:
		return "Go on with the instruction of this stage, then finish it too."
	}
}

func sameName(stage Stage, name string) bool {
	return name != "" && (stage.ID == name || strings.EqualFold(strings.TrimSpace(stage.Name), strings.TrimSpace(name)))
}

func conflict(message string) error {
	return failures.New(failures.KindConflict, message)
}
