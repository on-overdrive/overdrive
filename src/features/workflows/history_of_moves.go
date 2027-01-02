package workflows

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/shared/database"
)

// Mover tells who moved a task.
type Mover string

// Movers.
const (
	MoverAgent       Mover = "agent"
	MoverUser        Mover = "user"
	MoverPullRequest Mover = "pullRequest"
	MoverChecks      Mover = "checks"
)

// CheckResult tells what the checks of the project gave for a move.
type CheckResult string

// Check results; empty for a stage that asks for none.
const (
	CheckRunning CheckResult = "running"
	CheckPassed  CheckResult = "passed"
	CheckFailed  CheckResult = "failed"
	// CheckChanged tells that the files changed while the checks ran.
	CheckChanged CheckResult = "changed"
	// CheckMissing tells that the project has no command to check with.
	CheckMissing CheckResult = "missing"
	// CheckCancelled tells that the user stopped the checks, or moved the task.
	CheckCancelled CheckResult = "cancelled"
	// CheckInterrupted tells that Overdrive closed while the checks ran.
	CheckInterrupted CheckResult = "interrupted"
)

// Act tells what the user did with a task that stayed in its stage.
type Act string

// Acts; empty for a move, for what agents and checks do, and for the lines
// written before acts were kept.
const (
	// ActTaken tells that the user took the task from its agent.
	ActTaken Act = "taken"
	// ActGivenBack tells that the user gave the task to the agent.
	ActGivenBack Act = "givenBack"
	// ActResumed tells that the user had the agent of a stalled task go on.
	ActResumed Act = "resumed"
)

// TaskMove is a line of the history of a task: a move from a stage to another
// or, when both are the same, what happened in that stage.
type TaskMove struct {
	ID          int64     `json:"id"`
	WorkflowID  string    `json:"workflowId"`
	FromStageID string    `json:"fromStageId"`
	FromStage   string    `json:"fromStage"`
	ToStageID   string    `json:"toStageId"`
	ToStage     string    `json:"toStage"`
	MovedAt     time.Time `json:"movedAt"`
	MovedBy     Mover     `json:"movedBy"`
	// Report is what the agent said of its work.
	Report string      `json:"report"`
	Checks CheckResult `json:"checks"`
	// Base is what bringing in the latest base gave; nil when nobody asked.
	Base *BaseStep `json:"base"`
	// Output is the end of what failing checks printed.
	Output string `json:"output"`
	// Stopped tells that the task went to the user, having come back too often.
	Stopped bool `json:"stopped"`
	// Unconfined tells that the checks ran outside the sandbox of the agent, as
	// the user allowed.
	Unconfined bool `json:"unconfined"`
	Act        Act  `json:"act"`
	// Agent is the provider of the agent the task had then; empty when unknown.
	Agent string `json:"agent"`
	// session is the conversation of the agent when the task left the stage.
	session Session
}

// arrives reports whether the task changed stage.
func (move TaskMove) arrives() bool {
	return move.FromStageID != move.ToStageID
}

// step is what a move adds to the history.
type step struct {
	by     Mover
	report string
	checks CheckResult
	base   *BaseStep
	output string
	// unconfined tells that the checks ran outside the sandbox of the agent.
	unconfined bool
	session    Session
	// agent is the provider of the agent of the task.
	agent string
	// recorded is the line of the checks that ran for this move; zero without.
	recorded int64
}

// Moves returns the history of a task, oldest first.
func (service *Service) Moves(taskID string) ([]TaskMove, error) {
	return service.repository.moves(taskID)
}

// stepBy is what someone does with a task, with the agent and the conversation
// it has before it moves.
func (service *Service) stepBy(mover Mover, taskID string, report string) step {
	return step{
		by: mover, report: strings.TrimSpace(report),
		session: service.sessionOf(taskID), agent: service.providerOf(taskID),
	}
}

// providerOf is the provider of the agent of a task; empty when unknown, since
// a task moves without one too.
func (service *Service) providerOf(taskID string) string {
	agent, err := service.agents.Choice(taskID)
	if err != nil {
		slog.Warn("reading the agent of a task", "task", taskID, "error", err)
		return ""
	}
	return agent.ProviderIdentifier
}

// sessionOf is the conversation of the agent of a task; empty when unknown,
// since a task moves without one too.
func (service *Service) sessionOf(taskID string) Session {
	session, err := service.agents.Session(taskID)
	if err != nil {
		slog.Warn("reading the conversation of a task", "task", taskID, "error", err)
		return Session{}
	}
	return session
}

// moveTo puts a task in a stage, or keeps it there after a failed check, and
// adds it to the history. A task that came back too often goes to the user.
func (service *Service) moveTo(current place, target Stage, added step) (place, error) {
	service.dropChecks(current.taskID)
	history, err := service.repository.moves(current.taskID)
	if err != nil {
		return current, err
	}
	move := TaskMove{
		ID: added.recorded, WorkflowID: current.workflow.ID,
		FromStageID: current.stage.ID, FromStage: current.stage.Name, ToStageID: target.ID, ToStage: target.Name,
		MovedAt: service.now(), MovedBy: added.by, Report: added.report, Checks: added.checks, Output: added.output, Base: added.base,
		Unconfined: added.unconfined, Agent: added.agent, session: added.session,
	}
	placement := Placement{TaskID: current.taskID, WorkflowID: current.workflow.ID, StageID: target.ID}
	arrived := current
	if target.ID == current.stage.ID {
		// It stays with whoever has it: whom the stage is for, when nobody
		// else was chosen.
		if current.owner != target.Owner {
			placement.Owner = current.owner
		}
		move.Stopped = current.stopped
	} else {
		arrived.stage, arrived.owner, arrived.stopped = target, target.Owner, false
	}
	if !arrived.forUser() && target.tooManyRounds(append(history, move)) {
		move.Stopped, arrived.stopped = true, true
		arrived.owner, placement.Owner = OwnerHuman, OwnerHuman
	}
	service.touch(current.taskID)
	if err := service.repository.placeWith(placement, move); err != nil {
		return arrived, err
	}
	service.followTests(arrived)
	return arrived, nil
}

// tooManyRounds reports whether the agents go round a stage more than it
// allows, the last line of the history included.
func (stage Stage) tooManyRounds(history []TaskMove) bool {
	last := history[len(history)-1]
	if stage.MaximumRounds <= 0 || stage.Owner != OwnerAgent || stage.Final || last.MovedBy == MoverUser {
		return false
	}
	return stage.rounds(history) > stage.MaximumRounds
}

// rounds counts the times a task came to a stage, and those its checks
// failed there, since the user last had a hand in it.
func (stage Stage) rounds(history []TaskMove) int {
	rounds := 0
	for _, move := range history {
		here := move.ToStageID == stage.ID
		switch {
		case move.Act == ActResumed:
			// It changes nothing to who has the task, nor to where it is.
		case move.MovedBy == MoverUser:
			rounds = 0
			if here {
				rounds = 1
			}
		case here && (move.arrives() || move.Checks == CheckFailed || move.Checks == CheckChanged || move.Base.stops()):
			rounds++
		}
	}
	return rounds
}

const moveColumns = `id, workflow_id, from_stage_id, from_stage, to_stage_id, to_stage, moved_at, moved_by, report,
	session_id, provider_identifier, checks, output, stopped, base, unconfined, act, agent`

func (repository *Repository) moves(taskID string) ([]TaskMove, error) {
	rows, err := repository.database.Query(`SELECT `+moveColumns+` FROM workflow_moves WHERE task_id = ? ORDER BY id`, taskID)
	if err != nil {
		return nil, fmt.Errorf("listing the moves of the task: %w", err)
	}
	defer rows.Close()

	moves := []TaskMove{}
	for rows.Next() {
		move, err := scanMove(rows)
		if err != nil {
			return nil, fmt.Errorf("reading a move of the task: %w", err)
		}
		moves = append(moves, move)
	}
	return moves, rows.Err()
}

// scanMove reads other columns, then those of a move.
func scanMove(source row, others ...any) (TaskMove, error) {
	var move TaskMove
	var movedAt, base string
	err := source.Scan(append(others, &move.ID, &move.WorkflowID, &move.FromStageID, &move.FromStage, &move.ToStageID, &move.ToStage,
		&movedAt, &move.MovedBy, &move.Report, &move.session.ID, &move.session.ProviderIdentifier, &move.Checks, &move.Output, &move.Stopped, &base, &move.Unconfined, &move.Act, &move.Agent)...)
	move.MovedAt = database.ParseTime(movedAt)
	if err == nil && base != "" {
		move.Base = &BaseStep{}
		err = json.Unmarshal([]byte(base), move.Base)
	}
	return move, err
}

// isStopped reports whether the last thing that happened to a task is that it
// came back too often.
func (repository *Repository) isStopped(taskID string) (bool, error) {
	var stopped bool
	err := repository.database.QueryRow(`SELECT stopped FROM workflow_moves WHERE task_id = ? ORDER BY id DESC LIMIT 1`, taskID).Scan(&stopped)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("reading the last move of the task: %w", err)
	}
	return stopped, nil
}

// placeWith records where a task is and how it got there, both or neither.
func (repository *Repository) placeWith(placement Placement, move TaskMove) error {
	transaction, err := repository.database.Begin()
	if err != nil {
		return fmt.Errorf("moving the task: %w", err)
	}
	defer func() { _ = transaction.Rollback() }()
	if err := savePlacement(transaction, placement); err != nil {
		return err
	}
	if _, err := recordMove(transaction, placement.TaskID, move); err != nil {
		return err
	}
	if err := transaction.Commit(); err != nil {
		return fmt.Errorf("moving the task: %w", err)
	}
	return nil
}

type executor interface {
	Exec(statement string, arguments ...any) (sql.Result, error)
}

// recordMove adds a line to the history of a task, in place of the one with
// its identifier when it has one, and returns the identifier.
func recordMove(connection executor, taskID string, move TaskMove) (int64, error) {
	var identifier any
	if move.ID != 0 {
		identifier = move.ID
	}
	base := ""
	if move.Base != nil {
		encoded, err := json.Marshal(move.Base)
		if err != nil {
			return 0, fmt.Errorf("writing the base of the move: %w", err)
		}
		base = string(encoded)
	}
	result, err := connection.Exec(`INSERT OR REPLACE INTO workflow_moves (`+moveColumns+`, task_id)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		identifier, move.WorkflowID, move.FromStageID, move.FromStage, move.ToStageID, move.ToStage,
		database.FormatTime(move.MovedAt), string(move.MovedBy), move.Report, move.session.ID, move.session.ProviderIdentifier,
		string(move.Checks), move.Output, move.Stopped, base, move.Unconfined, string(move.Act), move.Agent, taskID)
	if err != nil {
		return 0, fmt.Errorf("recording the move of the task: %w", err)
	}
	return result.LastInsertId()
}

// lastReport is what the agent that brought the task to its stage said, or the
// one that was done there and left the merge to the user.
func (current place) lastReport(history []TaskMove) string {
	for index := len(history) - 1; index >= 0; index-- {
		if move := history[index]; (move.arrives() || move.waitsForMerge()) && move.ToStageID == current.stage.ID {
			return move.Report
		}
	}
	return ""
}

// withReport adds what the previous agent said to a message.
func withReport(message string, fromStage string, report string) string {
	if strings.TrimSpace(report) == "" {
		return message
	}
	return message + "\n\nReport of the stage “" + fromStage + "”:\n\n" + strings.TrimSpace(report)
}
