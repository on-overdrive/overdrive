package workflows

import (
	"context"
	"log/slog"

	"github.com/overdrive-app/overdrive/src/domain"
)

// Checks runs the checks of a project on the worktree of a task.
type Checks interface {
	// Configured reports whether the user gave a command to check with.
	Configured(taskID string) (bool, error)
	// Run runs it, until the context is cancelled.
	Run(ctx context.Context, taskID string) (CheckOutcome, error)
}

// CheckOutcome is what the checks gave.
type CheckOutcome struct {
	Passed bool
	// Changed tells that the files of the worktree changed meanwhile.
	Changed bool
	// Output is the end of what they printed.
	Output string
}

// runningChecks are the checks a task waits for before it moves on.
type runningChecks struct {
	started place
	target  Stage
	step    step
	cancel  context.CancelFunc
}

// UseChecks sets what runs the checks of the stages, once at start. Those that
// ran when the application closed gave nothing: their tasks stay.
func UseChecks(service *Service, checks Checks) error {
	service.moving.Lock()
	defer service.moving.Unlock()
	service.checks = checks
	return service.repository.interruptChecks()
}

// StopChecks stops the checks that run when the application closes. Their
// history tells so at the next start.
func StopChecks(service *Service) {
	service.moving.Lock()
	defer service.moving.Unlock()
	for taskID, running := range service.checking {
		delete(service.checking, taskID)
		running.cancel()
	}
}

// Checking returns the tasks whose checks run.
func (service *Service) Checking() []string {
	service.moving.Lock()
	defer service.moving.Unlock()
	taskIDs := []string{}
	for taskID := range service.checking {
		taskIDs = append(taskIDs, taskID)
	}
	return taskIDs
}

// CancelChecks stops the checks of a task, which stays in its stage.
func (service *Service) CancelChecks(taskID string) {
	service.moving.Lock()
	defer service.moving.Unlock()
	service.dropChecks(taskID)
}

// StopChecksOf stops the checks of a task and waits for their end, before its
// worktree is removed. It returns what starts them again when the task stays
// after all.
func StopChecksOf(service *Service, taskID string) (resume func()) {
	service.moving.Lock()
	running, found := service.checking[taskID]
	lastRun, runs := service.lastRuns[taskID]
	service.dropChecks(taskID)
	service.moving.Unlock()
	if runs {
		<-lastRun
	}
	return func() {
		if found {
			service.resumeChecks(running)
		}
	}
}

// resumeChecks runs again checks that were stopped, when their task has not
// moved since.
func (service *Service) resumeChecks(stopped runningChecks) {
	service.moving.Lock()
	defer service.moving.Unlock()
	taskID := stopped.started.taskID
	current, found, err := service.locate(taskID)
	if err == nil && found && current.isAt(stopped.started) {
		_, err = service.startChecks(current, stopped.target, &stopped.step)
	}
	if err != nil {
		slog.Error("starting the checks of a task again", "task", taskID, "error", err)
	}
}

// dropChecks forgets the checks of a task that moves or that nobody waits for.
func (service *Service) dropChecks(taskID string) {
	running, found := service.checking[taskID]
	if !found {
		return
	}
	delete(service.checking, taskID)
	running.cancel()
	if err := service.repository.setChecks(running.step.recorded, CheckCancelled); err != nil {
		slog.Error("recording cancelled checks", "task", taskID, "error", err)
	}
	service.announceChecks(taskID, false)
}

// mustCheck reports whether a task cannot leave its stage for another before
// checks pass: only on its way forward, since a return needs none.
func (current place) mustCheck(target Stage) bool {
	return current.stage.Checks && current.stage.Owner == OwnerAgent && !current.workflow.returnsTo(current.stage, target)
}

// returnsTo reports whether a stage sends the work back to an earlier one. A
// stage that only leads to earlier ones, such as one that fixes what a review
// found, goes forward to them.
func (workflow Workflow) returnsTo(from Stage, target Stage) bool {
	earlier := workflow.before(from)
	if target.Final || !earlier[target.ID] {
		return false
	}
	linked := false
	for _, next := range workflow.after(from.ID) {
		if next.Final || !earlier[next.ID] {
			return true
		}
		linked = linked || next.ID == target.ID
	}
	return !linked
}

// startChecks runs the checks a move needs, and reports whether it did. The
// step then tells what they gave when there is nothing to run.
func (service *Service) startChecks(current place, target Stage, added *step) (bool, error) {
	if service.checks == nil || !current.mustCheck(target) {
		return false, nil
	}
	if running, found := service.checking[current.taskID]; found && running.step.by == MoverPullRequest && added.by == MoverAgent {
		// The pull request opened before the agent was done: it has the last word.
		service.dropChecks(current.taskID)
	} else if found {
		return false, conflict("the checks of the project already run: end your turn, you will be told what they give")
	}
	configured, err := service.checks.Configured(current.taskID)
	if err != nil {
		return false, err
	}
	if !configured {
		added.checks = CheckMissing
		return false, nil
	}
	added.recorded, err = recordMove(service.repository.database, current.taskID, TaskMove{
		WorkflowID: current.workflow.ID, FromStageID: current.stage.ID, FromStage: current.stage.Name,
		ToStageID: current.stage.ID, ToStage: current.stage.Name, MovedAt: service.now(), MovedBy: MoverChecks,
		Report: added.report, Checks: CheckRunning, Stopped: current.stopped, session: added.session,
	})
	if err != nil {
		return false, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	ended := make(chan struct{})
	service.checking[current.taskID] = runningChecks{started: current, target: target, step: *added, cancel: cancel}
	previous, runs := service.lastRuns[current.taskID]
	service.lastRuns[current.taskID] = ended
	service.announceChecks(current.taskID, true)
	go func() {
		defer cancel()
		if runs {
			// Two runs in one worktree would disturb each other.
			<-previous
		}
		outcome, err := service.checks.Run(ctx, current.taskID)
		close(ended)
		service.forgetRun(current.taskID, ended)
		if err != nil {
			outcome = CheckOutcome{Output: "The checks could not run: " + err.Error()}
		}
		service.endChecks(current.taskID, added.recorded, outcome)
	}()
	return true, nil
}

// forgetRun drops a run that ended, unless another one followed it.
func (service *Service) forgetRun(taskID string, ended chan struct{}) {
	service.moving.Lock()
	defer service.moving.Unlock()
	if service.lastRuns[taskID] == ended {
		delete(service.lastRuns, taskID)
	}
}

// endChecks moves a task on once its checks pass, or tells its agent what
// failed.
func (service *Service) endChecks(taskID string, recorded int64, outcome CheckOutcome) {
	service.moving.Lock()
	defer service.moving.Unlock()
	running, found := service.checking[taskID]
	if !found || running.step.recorded != recorded {
		return
	}
	current, err := service.located(taskID)
	if err != nil || !current.isAt(running.started) {
		service.dropChecks(taskID)
		return
	}
	delete(service.checking, taskID)
	service.announceChecks(taskID, false)
	if outcome.Passed && !outcome.Changed {
		running.step.checks = CheckPassed
		if _, err := service.arrive(current, running.target, running.step); err != nil {
			slog.Error("moving a task whose checks passed", "task", taskID, "error", err)
			service.announce(current, err.Error())
		}
		return
	}
	service.returnChecks(current, running.step, outcome)
}

// returnChecks gives what failed to the agent of the stage, which the task
// does not leave.
func (service *Service) returnChecks(current place, failed step, outcome CheckOutcome) {
	failed.by, failed.checks, failed.output = MoverChecks, CheckFailed, outcome.Output
	message := "The checks of the project failed, so the task stays in the stage “" + current.stage.Name + "”. " +
		"Fix what fails, then finish this stage again. The end of their output:\n\n" + outcome.Output
	if outcome.Passed {
		failed.checks = CheckChanged
		message = "The files of the worktree changed while the checks of the project ran, so their result says nothing of them. " +
			"Finish the stage “" + current.stage.Name + "” again once nothing changes any more. " +
			"When the checks write files themselves, have git ignore them, or commit what they generate."
	}
	stayed, err := service.moveTo(current, current.stage, failed)
	if err != nil {
		slog.Error("recording failed checks", "task", current.taskID, "error", err)
		return
	}
	if stayed.forUser() {
		service.announce(stayed, "")
		return
	}
	service.passOn(stayed, conversation{}, message)
}

// arrive moves a task that nobody moves by hand, and has the agent of its new
// stage start.
func (service *Service) arrive(current place, target Stage, added step) (string, error) {
	arrived, err := service.moveTo(current, target, added)
	if err != nil {
		return "", err
	}
	if arrived.forUser() || arrived.stage.Final {
		service.announce(arrived, "")
		return "", nil
	}
	wanted, err := service.conversationIn(arrived, nil, added.session)
	if err != nil {
		return "", err
	}
	return service.passOn(arrived, wanted, withReport(arrived.arrivalMessage(), current.stage.Name, added.report)), nil
}

func (service *Service) announceChecks(taskID string, running bool) {
	if service.publisher != nil {
		service.publisher.Publish(domain.EventWorkflowChecksChanged, domain.WorkflowChecksChangedEvent{TaskID: taskID, Running: running})
	}
}

// checkingAdvice ends the turn of the agent: checks outlast a call of a tool.
func checkingAdvice(target Stage) string {
	return "The checks of the project run now. End your turn, without changing any file: the task moves on to “" + target.Name +
		"” once they pass, and you are told what failed otherwise."
}

func (repository *Repository) setChecks(recorded int64, result CheckResult) error {
	_, err := repository.database.Exec(`UPDATE workflow_moves SET checks = ? WHERE id = ?`, string(result), recorded)
	return err
}

func (repository *Repository) interruptChecks() error {
	_, err := repository.database.Exec(`UPDATE workflow_moves SET checks = ? WHERE checks = ?`, string(CheckInterrupted), string(CheckRunning))
	return err
}
