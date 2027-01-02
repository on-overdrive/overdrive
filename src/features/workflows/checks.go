package workflows

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/database"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// closingLimit is how long the application waits, when it closes, for the
// checks it stops: a process that does not die must not keep it open.
const closingLimit = 2 * time.Second

// Checks runs the checks of a project on the worktree of a task.
type Checks interface {
	// Configured reports whether the user gave a command to check with.
	Configured(taskID string) (bool, error)
	// Run does what is wanted, until the context is cancelled.
	Run(ctx context.Context, taskID string, wanted WantedChecks) (CheckOutcome, error)
}

// WantedChecks is what a task needs before it leaves its stage.
type WantedChecks struct {
	// LatestBase merges the latest base into its branch, first.
	LatestBase bool
	// Command runs the command of its project.
	Command bool
	// PullRequest tells that the branch is known to have one open, whose target
	// is then the only base.
	PullRequest bool
}

// CheckOutcome is what the checks gave.
type CheckOutcome struct {
	Passed bool
	// Changed tells that the files of the worktree changed meanwhile.
	Changed bool
	// Output is the end of what they printed.
	Output string
	// Base is nil when nobody asked for it, or when there is none.
	Base *BaseStep
	// Unconfined tells that they ran outside the sandbox of the agent, as the
	// user allowed.
	Unconfined bool
}

// runningChecks are the checks a task waits for before it moves on.
type runningChecks struct {
	started place
	target  Stage
	step    step
	wanted  WantedChecks
	cancel  context.CancelFunc
}

// UseChecks sets what runs the checks of the stages, once at start. Those that
// ran when the application closed gave nothing: their tasks stay.
func UseChecks(service *Service, checks Checks) error {
	service.moving.Lock()
	defer service.moving.Unlock()
	service.checks = checks
	return service.repository.interruptChecks(service.now())
}

// StopChecks stops the checks that run when the application closes, and waits
// a moment for their end, so that none goes on in a worktree without it. Their
// history tells so at the next start.
func StopChecks(service *Service) {
	service.moving.Lock()
	for taskID, running := range service.checking {
		delete(service.checking, taskID)
		running.cancel()
	}
	// Those cancelled just before may still be stopping too.
	lastRuns := maps.Clone(service.lastRuns)
	service.moving.Unlock()
	if !haveEnded(lastRuns, closingLimit) {
		slog.Warn("closing while checks still stop", "limit", closingLimit)
	}
}

// haveEnded waits for runs, and reports whether they all ended within a limit.
func haveEnded(runs map[string]chan struct{}, limit time.Duration) bool {
	expired := time.After(limit)
	for _, ended := range runs {
		select {
		case <-ended:
		case <-expired:
			return false
		}
	}
	return true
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
// checks pass, or before its branch has the latest base: unless the user marked
// the link as sending the work back. The links alone cannot tell a review that
// returns work from a fix that goes on to its review.
func (current place) mustCheck(target Stage) bool {
	return (current.stage.Checks || current.stage.LatestBase) && current.stage.Owner == OwnerAgent && !current.workflow.returns(current.stage, target)
}

func (workflow Workflow) returns(from Stage, target Stage) bool {
	return slices.ContainsFunc(workflow.Links, func(link Link) bool {
		return link.Returns && link.FromStageID == from.ID && link.ToStageID == target.ID
	})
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
	wanted := WantedChecks{LatestBase: current.stage.LatestBase}
	if current.stage.Checks {
		configured, err := service.checks.Configured(current.taskID)
		if err != nil {
			return false, err
		}
		wanted.Command = configured
	}
	if wanted == (WantedChecks{}) {
		added.checks = CheckMissing
		return false, nil
	}
	state, _, err := service.repository.pullRequestState(current.taskID)
	if err != nil {
		return false, err
	}
	// One that opened while the agent works is only noted so far.
	openedIn, err := service.repository.openedIn(current.taskID)
	if err != nil {
		return false, err
	}
	wanted.PullRequest = openedIn != "" || state == pullRequestOpen || state == pullRequestDraft
	added.recorded, err = recordMove(service.repository.database, current.taskID, TaskMove{
		WorkflowID: current.workflow.ID, FromStageID: current.stage.ID, FromStage: current.stage.Name,
		ToStageID: current.stage.ID, ToStage: current.stage.Name, MovedAt: service.now(), MovedBy: MoverChecks,
		Report: added.report, Checks: CheckRunning, Stopped: current.stopped, session: added.session, Agent: added.agent,
	})
	if err != nil {
		return false, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	ended := make(chan struct{})
	service.checking[current.taskID] = runningChecks{started: current, target: target, step: *added, wanted: wanted, cancel: cancel}
	previous, runs := service.lastRuns[current.taskID]
	service.lastRuns[current.taskID] = ended
	service.announceChecks(current.taskID, true)
	go func() {
		defer cancel()
		if runs {
			// Two runs in one worktree would disturb each other.
			<-previous
		}
		outcome, err := service.checks.Run(ctx, current.taskID, wanted)
		close(ended)
		service.forgetRun(current.taskID, ended)
		if err != nil {
			outcome = CheckOutcome{Output: "The checks could not run: " + failures.Text(err)}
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
	running.step.base, running.step.unconfined = outcome.Base, outcome.Unconfined
	if outcome.Base.stops() {
		service.returnBase(current, running.step)
		return
	}
	if !outcome.Passed || outcome.Changed {
		service.returnChecks(current, running.step, outcome)
		return
	}
	switch {
	case running.wanted.Command:
		running.step.checks = CheckPassed
	case current.stage.Checks:
		running.step.checks = CheckMissing
	default:
		running.step.checks = ""
	}
	// The user may have changed the workflow while the checks ran.
	target, exists := current.workflow.stage(running.target.ID)
	if !exists {
		running.step.by = MoverChecks
		service.stay(current, running.step, "The checks of the project passed, but the stage “"+running.target.Name+
			"” is no longer in the workflow, so the task stays in the stage “"+current.stage.Name+"”. "+
			"Finish this stage again, with one of the stages that follow it now.")
		return
	}
	if err := service.passed(current, target, running.step); err != nil {
		slog.Error("moving a task whose checks passed", "task", taskID, "error", err)
		service.announce(current, failures.Text(err))
	}
}

// passed moves on a task whose checks passed, unless its agent is done and its
// pull request has to be merged first.
func (service *Service) passed(current place, target Stage, added step) error {
	waits, err := service.mustMerge(current.taskID, target)
	if err != nil {
		return err
	}
	if waits {
		_, err = service.waitForMerge(current, target, added)
		return err
	}
	_, err = service.arrive(current, target, added)
	return err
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
	service.stay(current, failed, withBase(message, failed.base))
}

// stay keeps a task in its stage once its checks ended, and tells its agent
// why.
func (service *Service) stay(current place, added step, message string) {
	stayed, err := service.moveTo(current, current.stage, added)
	if err != nil {
		slog.Error("recording what the checks gave", "task", current.taskID, "error", err)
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
	return service.passOn(arrived, wanted, withBase(withReport(arrived.arrivalMessage(), current.stage.Name, added.report), added.base)), nil
}

func (service *Service) announceChecks(taskID string, running bool) {
	if service.publisher != nil {
		service.publisher.Publish(domain.EventWorkflowChecksChanged, domain.WorkflowChecksChangedEvent{TaskID: taskID, Running: running})
	}
}

// checkingAdvice ends the turn of the agent: checks outlast a call of a tool.
func checkingAdvice(current Stage, target Stage) string {
	running := "The checks of the project run now."
	if current.LatestBase {
		running = "Overdrive brings the latest base into the branch and runs the checks of the project now."
	}
	once := "once they pass"
	if target.endsOnMerge() {
		once += " and its pull request is merged"
	}
	return running + " End your turn, without changing any file: the task moves on to “" + target.Name +
		"” " + once + ", and you are told what failed otherwise."
}

func (repository *Repository) setChecks(recorded int64, result CheckResult) error {
	_, err := repository.database.Exec(`UPDATE workflow_moves SET checks = ? WHERE id = ?`, string(result), recorded)
	return err
}

func (repository *Repository) interruptChecks(at time.Time) error {
	_, err := repository.database.Exec(`INSERT OR REPLACE INTO workflow_holds (`+holdColumns+`)
		SELECT moves.task_id, moves.workflow_id, moves.from_stage_id, ?, '', '', ? FROM workflow_moves AS moves
		JOIN tasks ON tasks.id = moves.task_id JOIN workflows ON workflows.id = moves.workflow_id
		WHERE moves.checks = ?`, string(HoldInterrupted), database.FormatTime(at), string(CheckRunning))
	if err != nil {
		return fmt.Errorf("recording the interrupted checks: %w", err)
	}
	_, err = repository.database.Exec(`UPDATE workflow_moves SET checks = ? WHERE checks = ?`, string(CheckInterrupted), string(CheckRunning))
	return err
}
