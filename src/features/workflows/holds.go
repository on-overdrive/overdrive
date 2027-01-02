package workflows

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/database"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const (
	// holdInterval is how often the tasks at rest are looked at.
	holdInterval = 15 * time.Second
	// restLimit is how long the agent of a stage may rest before its task
	// counts as stalled: a message may still be on its way to it.
	restLimit = time.Minute
	// backgroundRestLimit is the limit while commands of the agent still run in
	// the background: their end wakes it, unless they never end.
	backgroundRestLimit = 20 * time.Minute
)

// HoldReason tells why a task in a stage of an agent does not move on.
type HoldReason string

// Hold reasons.
const (
	// HoldHandOver waits for the previous agent to end its turn, which is no
	// stall.
	HoldHandOver HoldReason = "handOver"
	// HoldPaused waits for automatic work to be allowed again.
	HoldPaused HoldReason = "paused"
	// HoldNotTold tells that the agent could not get its instruction.
	HoldNotTold HoldReason = "notTold"
	// HoldStopped tells that the agent does not run.
	HoldStopped HoldReason = "stopped"
	// HoldTurnEnded tells that the agent rests without having finished the stage.
	HoldTurnEnded HoldReason = "turnEnded"
	// HoldInterrupted tells that Overdrive closed while the checks ran.
	HoldInterrupted HoldReason = "interrupted"
)

// PausedError is why an agent gets no work for now, while automatic work is
// held back: it may later, without the user.
type PausedError struct{ Reason string }

func (paused PausedError) Error() string { return paused.Reason }

// Rest tells how the agent of a task rests.
type Rest struct {
	// Runs tells that the agent waits for a message, rather than being stopped.
	Runs bool
	// Since is zero when unknown.
	Since time.Time
	// InBackground tells that commands it started still run.
	InBackground bool
}

// Hold is a task that does not move on, for the interface.
type Hold struct {
	TaskID string     `json:"taskId"`
	Reason HoldReason `json:"reason"`
	// Detail is the error that caused it, if any.
	Detail string    `json:"detail"`
	Since  time.Time `json:"since"`
}

// hold is what the database keeps of a task that does not move on.
type hold struct {
	taskID     string
	workflowID string
	stageID    string
	reason     HoldReason
	detail     string
	// owed is what the agent was not told; nil for nothing.
	owed *owedInstruction
	at   time.Time
}

// owedInstruction is a handOver as the database keeps it.
type owedInstruction struct {
	Message    string `json:"message"`
	StartFresh bool   `json:"startFresh,omitempty"`
	SessionID  string `json:"sessionId,omitempty"`
	Owner      Owner  `json:"owner"`
	Automatic  bool   `json:"automatic,omitempty"`
	Restarts   bool   `json:"restarts,omitempty"`
}

func holdOf(next handOver, reason HoldReason, at time.Time) hold {
	return hold{
		taskID: next.arrived.taskID, workflowID: next.arrived.workflow.ID, stageID: next.arrived.stage.ID, reason: reason, at: at,
		owed: &owedInstruction{
			Message: next.instruction.Message, StartFresh: next.instruction.StartFresh, SessionID: next.instruction.SessionID,
			Owner: next.arrived.owner, Automatic: next.automatic, Restarts: next.restarts,
		},
	}
}

// Holds returns the tasks that stalled in the stage they are in.
func (service *Service) Holds() ([]Hold, error) {
	kept, err := service.repository.holds()
	if err != nil {
		return nil, err
	}
	holds := []Hold{}
	for _, each := range kept {
		if each.reason == HoldHandOver {
			continue
		}
		current, found, err := service.locate(each.taskID)
		if err != nil {
			return nil, err
		}
		if found && each.isIn(current) {
			holds = append(holds, Hold{TaskID: each.taskID, Reason: each.reason, Detail: each.detail, Since: each.at})
		}
	}
	return holds, nil
}

func (held hold) isIn(current place) bool {
	return held.workflowID == current.workflow.ID && held.stageID == current.stage.ID && current.forAgent()
}

func (current place) forAgent() bool {
	return current.owner == OwnerAgent && !current.stage.Final
}

// Resume has the agent of a stalled task go on, with what it was not told or
// else with a reminder of its stage. The user asks for it, so an agent they
// stopped starts again.
func (service *Service) Resume(taskID string) error {
	service.moving.Lock()
	defer service.moving.Unlock()
	current, err := service.located(taskID)
	if err != nil {
		return err
	}
	held, found, err := service.repository.hold(taskID)
	if err != nil {
		return err
	}
	if !found || held.reason == HoldHandOver || !held.isIn(current) {
		return conflict("this task goes on by itself already")
	}
	next := handOver{arrived: current}
	if held.owed != nil {
		next = held.owed.handOver(current)
		next.automatic = false
	} else {
		wanted, err := service.conversationIn(current, nil, service.sessionOf(taskID))
		if err != nil {
			return err
		}
		next.instruction = wanted.in(Instruction{TaskID: taskID, Message: current.reminder(held.reason)})
		next.restarts = wanted.isOther()
	}
	if err := service.deliverOwed(next, held); err != nil {
		return err
	}
	service.noteResumed(current)
	return nil
}

// noteResumed adds to the history that the user had an agent go on. The agent
// has its message by then, so a line that cannot be written undoes nothing.
func (service *Service) noteResumed(current place) {
	if _, err := recordMove(service.repository.database, current.taskID, TaskMove{
		WorkflowID: current.workflow.ID, FromStageID: current.stage.ID, FromStage: current.stage.Name,
		ToStageID: current.stage.ID, ToStage: current.stage.Name, MovedAt: service.now(), MovedBy: MoverUser, Act: ActResumed,
		Agent: service.providerOf(current.taskID),
	}); err != nil {
		slog.Error("recording that a task goes on", "task", current.taskID, "error", err)
	}
}

// deliverOwed delivers an instruction in place of a hold, which stays when
// that fails: trying may have taken it away.
func (service *Service) deliverOwed(next handOver, held hold) error {
	if err := service.deliver(next); err != nil {
		return errors.Join(err, service.repository.saveHold(held))
	}
	return nil
}

// withOwed joins to a message of the user what the agent of the stage was not
// told, so that writing to it makes up for that. It returns the hold too, for
// deliverOwed.
func (service *Service) withOwed(current place, instruction Instruction) (handOver, hold, bool, error) {
	held, found, err := service.repository.hold(current.taskID)
	if err != nil || !found || held.owed == nil || held.reason == HoldHandOver || !held.isIn(current) {
		return handOver{}, hold{}, false, err
	}
	next := held.owed.handOver(current)
	next.automatic = false
	next.instruction.Message += "\n\n" + instruction.Message
	next.instruction.StartFresh = next.instruction.StartFresh || instruction.StartFresh
	return next, held, true, nil
}

func (owed owedInstruction) handOver(arrived place) handOver {
	return handOver{
		arrived: arrived, automatic: owed.Automatic, restarts: owed.Restarts,
		instruction: Instruction{TaskID: arrived.taskID, Message: owed.Message, StartFresh: owed.StartFresh, SessionID: owed.SessionID},
	}
}

func (current place) reminder(reason HoldReason) string {
	if reason == HoldInterrupted {
		return "Overdrive closed while the checks of the project ran, so the task is still in the stage “" + current.stage.Name +
			"”. Finish this stage again to run them."
	}
	return "The task is still in the stage “" + current.stage.Name + "” of its workflow. Go on with the work of this stage, " +
		"then finish it with `stage_finish`. If you need an answer first, ask the user."
}

// holdBack keeps an instruction its agent could not get, and tells why.
func (service *Service) holdBack(next handOver, problem error) {
	taskID := next.arrived.taskID
	reason := HoldNotTold
	var paused PausedError
	if errors.As(problem, &paused) {
		reason = HoldPaused
	} else if runs, err := service.agents.Runs(taskID); err == nil && !runs {
		reason = HoldStopped
	}
	held := holdOf(next, reason, service.now())
	held.detail = failures.Text(problem)
	service.keep(held)
}

func (service *Service) keep(held hold) {
	if err := service.repository.saveHold(held); err != nil {
		slog.Error("recording a task that does not move on", "task", held.taskID, "error", err)
		return
	}
	service.announceHold(held.taskID)
}

// release forgets why a task that leaves the factory did not move on.
func (service *Service) release(taskID string) error {
	return service.forget(taskID, service.repository.removeHold)
}

// releaseIn forgets why a task did not move on in a stage, now that its agent
// was told what it had to be. An instruction that waits for the end of a turn
// stays, and so does what is owed in the stage the task went to meanwhile.
func (service *Service) releaseIn(told place) error {
	return service.forget(told.taskID, func(taskID string) (bool, error) {
		return service.repository.removeHoldIn(taskID, told.workflow.ID, told.stage.ID)
	})
}

// holdBackThere is holdBack for a task the user may have moved meanwhile,
// whose new stage has its own say.
func (service *Service) holdBackThere(next handOver, problem error) {
	service.moving.Lock()
	defer service.moving.Unlock()
	if current, err := service.located(next.arrived.taskID); err == nil && current.isAt(next.arrived) {
		service.holdBack(next, problem)
	}
}

// releaseWorking forgets why a task did not move on, now that its agent works:
// not what it was not told, which its work does not make up for.
func (service *Service) releaseWorking(taskID string) error {
	return service.forget(taskID, service.repository.removeHoldOwingNothing)
}

func (service *Service) forget(taskID string, remove func(string) (bool, error)) error {
	released, err := remove(taskID)
	if released {
		service.announceHold(taskID)
	}
	return err
}

func (service *Service) announceHold(taskID string) {
	if service.publisher != nil {
		service.publisher.Publish(domain.EventWorkflowHoldChanged, domain.WorkflowHoldChangedEvent{TaskID: taskID})
	}
}

// WatchHolds looks for the tasks that stalled, and has those held back go on
// once they may, until the context ends.
func WatchHolds(ctx context.Context, service *Service) {
	ticker := time.NewTicker(holdInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			service.watchHolds()
		}
	}
}

func (service *Service) watchHolds() {
	if !service.Enabled() {
		return
	}
	placements, err := service.repository.Placements()
	if err != nil {
		slog.Error("looking for the tasks that stalled", "error", err)
		return
	}
	for _, placement := range placements {
		if err := service.watchHold(placement.TaskID); err != nil {
			slog.Error("looking whether a task stalled", "task", placement.TaskID, "error", err)
		}
	}
}

func (service *Service) watchHold(taskID string) error {
	service.moving.Lock()
	defer service.moving.Unlock()
	current, found, err := service.locate(taskID)
	if err != nil || !found || !current.forAgent() {
		return err
	}
	if _, checking := service.checking[taskID]; checking {
		return nil
	}
	rest, rests := service.agents.Rest(taskID)
	if !rests {
		return service.releaseWorking(taskID)
	}
	held, isHeld, err := service.repository.hold(taskID)
	if err != nil {
		return err
	}
	if isHeld && held.isIn(current) {
		if held.owed != nil && (held.reason == HoldPaused || held.reason == HoldHandOver) {
			service.tryAgain(held.owed.handOver(current), held)
		}
		return nil
	}
	if !service.hasRested(taskID, rest) {
		return nil
	}
	held = hold{taskID: taskID, workflowID: current.workflow.ID, stageID: current.stage.ID, reason: HoldTurnEnded, at: service.now()}
	if !rest.Runs {
		held.reason = HoldStopped
	}
	service.keep(held)
	return nil
}

// tryAgain gives an agent the instruction it is owed, when it may work alone.
func (service *Service) tryAgain(next handOver, held hold) {
	if held.reason == HoldHandOver {
		// Taken first: the end of the turn may be giving it at the same time.
		waiting, found := service.takeWaiting(held.taskID)
		if !found {
			return
		}
		waiting.automatic = true
		if err := service.handOver(waiting); err != nil {
			service.holdBack(waiting, err)
		}
		return
	}
	next.automatic = true
	if err := service.agents.MayWorkAlone(held.taskID); err != nil {
		if failures.Text(err) != held.detail {
			service.holdBack(next, err)
		}
		return
	}
	if err := service.deliver(next); err != nil {
		service.holdBack(next, err)
	}
}

// hasRested reports whether an agent rests for too long. What it was told
// lately may not have started it yet.
func (service *Service) hasRested(taskID string, rest Rest) bool {
	limit := restLimit
	if rest.InBackground {
		limit = backgroundRestLimit
	}
	since := service.startedAt
	service.waitingMutex.Lock()
	touched := service.touched[taskID]
	service.waitingMutex.Unlock()
	for _, later := range []time.Time{rest.Since, touched} {
		if later.After(since) {
			since = later
		}
	}
	return service.now().Sub(since) >= limit
}

// touch notes that something just happened to a task, whose agent gets a
// moment to follow.
func (service *Service) touch(taskID string) {
	service.waitingMutex.Lock()
	defer service.waitingMutex.Unlock()
	service.touched[taskID] = service.now()
}

const holdColumns = `task_id, workflow_id, stage_id, reason, detail, owed, held_at`

func scanHold(source row) (hold, error) {
	var held hold
	var owed, at string
	if err := source.Scan(&held.taskID, &held.workflowID, &held.stageID, &held.reason, &held.detail, &owed, &at); err != nil {
		return hold{}, err
	}
	held.at = database.ParseTime(at)
	if owed == "" {
		return held, nil
	}
	held.owed = &owedInstruction{}
	return held, json.Unmarshal([]byte(owed), held.owed)
}

func (repository *Repository) holds() ([]hold, error) {
	rows, err := repository.database.Query(`SELECT ` + holdColumns + ` FROM workflow_holds ORDER BY held_at, task_id`)
	if err != nil {
		return nil, fmt.Errorf("listing the tasks that do not move on: %w", err)
	}
	defer rows.Close()
	holds := []hold{}
	for rows.Next() {
		held, err := scanHold(rows)
		if err != nil {
			return nil, fmt.Errorf("reading a task that does not move on: %w", err)
		}
		holds = append(holds, held)
	}
	return holds, rows.Err()
}

func (repository *Repository) hold(taskID string) (hold, bool, error) {
	held, err := scanHold(repository.database.QueryRow(`SELECT `+holdColumns+` FROM workflow_holds WHERE task_id = ?`, taskID))
	if errors.Is(err, sql.ErrNoRows) {
		return hold{}, false, nil
	}
	if err != nil {
		return hold{}, false, fmt.Errorf("reading why the task does not move on: %w", err)
	}
	return held, true, nil
}

func (repository *Repository) saveHold(held hold) error {
	owed := ""
	if held.owed != nil {
		encoded, err := json.Marshal(held.owed)
		if err != nil {
			return fmt.Errorf("writing the instruction of the task: %w", err)
		}
		owed = string(encoded)
	}
	_, err := repository.database.Exec(`INSERT OR REPLACE INTO workflow_holds (`+holdColumns+`) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		held.taskID, held.workflowID, held.stageID, string(held.reason), held.detail, owed, database.FormatTime(held.at))
	if err != nil {
		return fmt.Errorf("recording why the task does not move on: %w", err)
	}
	return nil
}

// removeHold forgets a hold other than a hand-over, and reports whether there
// was one.
func (repository *Repository) removeHold(taskID string) (bool, error) {
	return repository.deleteHold(`task_id = ? AND reason <> ?`, taskID, string(HoldHandOver))
}

// removeHoldIn is removeHold, for a hold of this stage alone.
func (repository *Repository) removeHoldIn(taskID string, workflowID string, stageID string) (bool, error) {
	return repository.deleteHold(`task_id = ? AND workflow_id = ? AND stage_id = ? AND reason <> ?`,
		taskID, workflowID, stageID, string(HoldHandOver))
}

// removeHoldOwingNothing is removeHold, unless the agent is owed something.
func (repository *Repository) removeHoldOwingNothing(taskID string) (bool, error) {
	return repository.deleteHold(`task_id = ? AND owed = ''`, taskID)
}

// removeHandOver forgets an instruction that waits for the end of a turn, and
// reports whether there was one: two callers never both get it.
func (repository *Repository) removeHandOver(taskID string) (bool, error) {
	return repository.deleteHold(`task_id = ? AND reason = ?`, taskID, string(HoldHandOver))
}

func (repository *Repository) deleteHold(condition string, arguments ...any) (bool, error) {
	result, err := repository.database.Exec(`DELETE FROM workflow_holds WHERE `+condition, arguments...)
	if err != nil {
		return false, fmt.Errorf("releasing the task: %w", err)
	}
	removed, err := result.RowsAffected()
	return removed > 0, err
}
