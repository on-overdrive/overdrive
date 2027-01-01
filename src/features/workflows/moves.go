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
// the agent, which goes on with it, unless checks have to pass first or the
// pull request has to be merged.
func Finish(service *Service, taskID string, finished string, next string, report string) (domain.WorkflowStanding, error) {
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
	leaving, err := service.leave(current, target, report)
	if err != nil {
		return domain.WorkflowStanding{}, err
	}
	if standing, checking, err := service.checkFirst(current, &leaving); err != nil || checking {
		return standing, err
	}
	if waits, err := service.mustMerge(taskID, target); err != nil {
		return domain.WorkflowStanding{}, err
	} else if waits {
		return service.waitForMerge(current, target, leaving.step)
	}
	moved, err := service.moveTo(current, target, leaving.step)
	if err != nil {
		return domain.WorkflowStanding{}, err
	}
	standing := moved.standing()
	if !service.takesOver(moved, leaving.conversation) {
		service.announce(moved, "")
		standing.Advice = adviceIn(moved)
		return standing, nil
	}
	service.passOn(moved, leaving.conversation, withReport(moved.arrivalMessage(), current.stage.Name, leaving.step.report))
	return leavingWork(standing), nil
}

// checkFirst runs the checks the departure of a task needs, and tells its
// agent to wait for them.
func (service *Service) checkFirst(current place, leaving *departure) (domain.WorkflowStanding, bool, error) {
	checking, err := service.startChecks(current, leaving.target, &leaving.step)
	if err != nil || !checking {
		return domain.WorkflowStanding{}, false, err
	}
	standing := current.standing()
	standing.Advice = checkingAdvice(current.stage, leaving.target)
	return standing, true, nil
}

// takesOver reports whether another agent works where a task arrived, or the
// same one in another conversation.
func (service *Service) takesOver(arrived place, wanted conversation) bool {
	if arrived.forUser() || arrived.stage.Final {
		return false
	}
	changes, err := service.changesAgent(arrived)
	if err != nil {
		slog.Warn("finding the agent of a stage", "task", arrived.taskID, "error", err)
	}
	return changes || wanted.isOther()
}

// Move puts a task in a stage by name, and gives the instruction of the stage
// to its agent. An agent follows the links and leaves alone the stages of the
// user, who does what they like, except to take a task back for changes.
func Move(service *Service, taskID string, stageName string, report string, byAgent bool) (domain.WorkflowStanding, error) {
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
	if !byAgent {
		added := step{by: MoverUser, report: strings.TrimSpace(report), session: service.sessionOf(taskID)}
		return service.moveAndInstruct(current, target, added)
	}
	leaving, err := service.leave(current, target, report)
	if err != nil {
		return domain.WorkflowStanding{}, err
	}
	if back, found := current.changesFrom(); found && back.stage.ID == target.ID {
		return service.takeBack(current, back, leaving)
	}
	if standing, checking, err := service.checkFirst(current, &leaving); err != nil || checking {
		return standing, err
	}
	if waits, err := service.mustMerge(taskID, target); err != nil {
		return domain.WorkflowStanding{}, err
	} else if waits {
		return service.waitForMerge(current, target, leaving.step)
	}
	return service.moveAndInstruct(current, target, leaving.step)
}

func (service *Service) moveAndInstruct(current place, target Stage, added step) (domain.WorkflowStanding, error) {
	moved, err := service.moveTo(current, target, added)
	if err != nil {
		return domain.WorkflowStanding{}, err
	}
	standing := moved.standing()
	if problem := service.instructArrival(moved, current.stage.Name, added); problem != "" {
		standing.Advice = "Its agent did not get the instruction of the stage: " + problem
	}
	return standing, nil
}

// takeBack returns a task to its agent for changes: what to do is what the
// user just asked, not the instruction of the stage. The user asked for them,
// so the rounds start again.
func (service *Service) takeBack(current place, back changes, leaving departure) (domain.WorkflowStanding, error) {
	leaving.step.by = MoverUser
	moved, err := service.moveTo(current, back.stage, leaving.step)
	if err != nil {
		return domain.WorkflowStanding{}, err
	}
	standing := moved.standing()
	if service.takesOver(moved, leaving.conversation) {
		message := "The user asked for changes to this task in their last message to the previous agent: " +
			"make them, then finish the stage “" + moved.stage.Name + "” with “" + back.next.Name + "” as the next stage."
		service.passOn(moved, leaving.conversation, withReport(message, current.stage.Name, leaving.step.report))
		return leavingWork(standing), nil
	}
	service.announce(moved, "")
	standing.Advice = "Make the changes the user asked for, then finish this stage with “" + back.next.Name + "” as the next stage."
	return standing, nil
}

// ObservePullRequest moves a task when its pull request opens or is merged.
// The first state read only tells where things stand: a workflow added over
// open pull requests moves nothing. Only a task that waits for its merge ends
// on a first state that tells of it.
func ObservePullRequest(service *Service, taskID string, state string) error {
	service.moving.Lock()
	defer service.moving.Unlock()
	known, seen, err := service.repository.pullRequestState(taskID)
	if err == nil && state != pullRequestOpen && state != pullRequestDraft {
		// One that opened while the agent worked is closed since.
		err = service.repository.saveOpenedIn(taskID, "")
	}
	if err != nil || (seen && (state == known || state == "")) {
		return err
	}
	current, found, err := service.locate(taskID)
	if err != nil {
		return err
	}
	openedIn, err := service.repository.openedIn(taskID)
	if err != nil {
		return err
	}
	if later, err := service.movesLater(current, found, taskID, state, openedIn); err != nil || (seen && later) {
		return err
	}
	waits := false
	if !seen && found && state == pullRequestMerged {
		if waits, err = service.waitsForMerge(current); err != nil {
			return err
		}
	}
	if err := service.repository.savePullRequestState(taskID, state); err != nil {
		return err
	}
	if openedIn != "" && state == pullRequestOpen && openedIn != current.stage.ID {
		// The task moved on by itself since: the opening has nothing to add.
		return nil
	}
	if (!seen && !waits) || !found || current.stage.Final {
		return nil
	}
	target, found := current.workflow.pullRequestStage(state)
	if !found || target.ID == current.stage.ID {
		return nil
	}
	added := step{by: MoverPullRequest, session: service.sessionOf(taskID)}
	if _, running := service.checking[taskID]; running && state == pullRequestOpen {
		// The agent finished its stage too: its checks move the task on.
		return nil
	}
	// A merge is done, whatever the checks say.
	if state == pullRequestOpen {
		if checking, err := service.startChecks(current, target, &added); err != nil || checking {
			return err
		}
	}
	_, err = service.moveAndInstruct(current, target, added)
	return err
}

// instructArrival gives its instruction to the agent of a task that arrived
// in a stage, and returns why it could not.
func (service *Service) instructArrival(arrived place, fromStage string, added step) string {
	wanted, err := service.conversationIn(arrived, nil, added.session)
	if err != nil {
		slog.Warn("finding the conversation of a stage", "task", arrived.taskID, "error", err)
	}
	silent := strings.TrimSpace(arrived.stage.Instruction) == "" && !wanted.isOther()
	if silent || arrived.stage.Final || arrived.forUser() {
		service.announce(arrived, "")
		return ""
	}
	return service.passOn(arrived, wanted, withReport(arrived.arrivalMessage(), fromStage, added.report))
}

// passOn gives a message nobody sends by hand to the agent of the stage a
// task arrived in, and returns why it could not.
func (service *Service) passOn(arrived place, wanted conversation, message string) string {
	problem := ""
	instruction := wanted.in(Instruction{TaskID: arrived.taskID, Message: message})
	if err := service.deliver(handOver{arrived: arrived, instruction: instruction, automatic: true, restarts: wanted.isOther()}); err != nil {
		slog.Warn("giving the instruction of a stage", "task", arrived.taskID, "error", err)
		problem = err.Error()
		service.holdBack(handOver{arrived: arrived, instruction: instruction, automatic: true, restarts: wanted.isOther()}, err)
	}
	service.announce(arrived, problem)
	return problem
}

// movesLater reports whether a pull request moves its task at a later reading:
// once its closed workflow opens again, or once the agent at work in a stage
// with checks ends its turn, unless it finishes the stage itself.
func (service *Service) movesLater(current place, found bool, taskID string, state string, openedIn string) (bool, error) {
	if !service.Enabled() {
		return false, nil
	}
	if !found {
		_, placed, err := service.repository.placementOf(taskID)
		return placed, err
	}
	if state != pullRequestOpen || (openedIn != "" && openedIn != current.stage.ID) {
		return false, nil
	}
	target, moves := current.workflow.pullRequestStage(state)
	if !moves || target.ID == current.stage.ID || service.checks == nil || !current.mustCheck(target) || !service.agents.Busy(taskID) {
		return false, nil
	}
	return true, service.repository.saveOpenedIn(taskID, current.stage.ID)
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
			TaskID: arrived.taskID, Stage: arrived.stage.Name, Problem: problem, Stopped: arrived.stopped,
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
	case arrived.stopped:
		return "The task came to this stage too often: the user decides what comes next. End your turn with a short summary of what blocks it."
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
