package workflows

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/overdrive-app/overdrive/src/shared/database"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const workflowColumns = `id, name, icon, stages, links, input, created_at`

// Repository stores the workflows and the place of the tasks in them.
type Repository struct {
	database *sql.DB
}

// NewRepository returns a repository backed by the database.
func NewRepository(connection *sql.DB) *Repository {
	return &Repository{database: connection}
}

// List returns the workflows that are not closed, oldest first.
func (repository *Repository) List() ([]Workflow, error) {
	rows, err := repository.database.Query(`SELECT ` + workflowColumns + ` FROM workflows WHERE closed = 0 ORDER BY created_at, id`)
	if err != nil {
		return nil, fmt.Errorf("listing the workflows: %w", err)
	}
	defer rows.Close()

	workflows := []Workflow{}
	for rows.Next() {
		workflow, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("reading a workflow: %w", err)
		}
		workflows = append(workflows, workflow)
	}
	return workflows, rows.Err()
}

// Find returns one workflow.
func (repository *Repository) Find(id string) (Workflow, error) {
	workflow, err := scan(repository.database.QueryRow(`SELECT `+workflowColumns+` FROM workflows WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Workflow{}, failures.New(failures.KindNotFound, "this workflow no longer exists")
	}
	if err != nil {
		return Workflow{}, fmt.Errorf("reading the workflow: %w", err)
	}
	return workflow, nil
}

// findOpen returns a workflow, unless it is closed.
func (repository *Repository) findOpen(id string) (Workflow, bool, error) {
	workflow, err := repository.Find(id)
	if err != nil {
		return Workflow{}, false, err
	}
	closed, err := repository.isClosed(id)
	return workflow, err == nil && !closed, err
}

// Save adds the workflow or replaces the one with its identifier.
func (repository *Repository) Save(workflow Workflow) error {
	stages, err := json.Marshal(workflow.Stages)
	if err != nil {
		return fmt.Errorf("writing the stages: %w", err)
	}
	links, err := json.Marshal(workflow.Links)
	if err != nil {
		return fmt.Errorf("writing the links: %w", err)
	}
	input, err := encodeInput(workflow.Input)
	if err != nil {
		return err
	}
	_, err = repository.database.Exec(`INSERT INTO workflows (`+workflowColumns+`)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET name = excluded.name, icon = excluded.icon,
			stages = excluded.stages, links = excluded.links, input = excluded.input`,
		workflow.ID, workflow.Name, workflow.Icon, string(stages), string(links), input, database.FormatTime(workflow.CreatedAt))
	if err != nil {
		return fmt.Errorf("saving the workflow: %w", err)
	}
	return nil
}

// Placements returns the place of every task the user put somewhere.
func (repository *Repository) Placements() ([]Placement, error) {
	rows, err := repository.database.Query(`SELECT task_id, workflow_id, stage_id, owner FROM workflow_placements`)
	if err != nil {
		return nil, fmt.Errorf("listing the places of the tasks: %w", err)
	}
	defer rows.Close()

	placements := []Placement{}
	for rows.Next() {
		var placement Placement
		if err := rows.Scan(&placement.TaskID, &placement.WorkflowID, &placement.StageID, &placement.Owner); err != nil {
			return nil, fmt.Errorf("reading the place of a task: %w", err)
		}
		placements = append(placements, placement)
	}
	return placements, rows.Err()
}

// savePlacement records where a task is, in place of where it was.
func savePlacement(connection executor, placement Placement) error {
	_, err := connection.Exec(`INSERT INTO workflow_placements (task_id, workflow_id, stage_id, owner)
		VALUES (?, ?, ?, ?)
		ON CONFLICT (task_id) DO UPDATE SET workflow_id = excluded.workflow_id,
			stage_id = excluded.stage_id, owner = excluded.owner`,
		placement.TaskID, placement.WorkflowID, placement.StageID, string(placement.Owner))
	if err != nil {
		return fmt.Errorf("placing the task: %w", err)
	}
	// What held it in another stage holds it no more.
	if _, err := connection.Exec(`DELETE FROM workflow_holds WHERE task_id = ? AND (workflow_id <> ? OR stage_id <> ?)`,
		placement.TaskID, placement.WorkflowID, placement.StageID); err != nil {
		return fmt.Errorf("releasing the task: %w", err)
	}
	return nil
}

// Place records where a task is, for one that did not move.
func (repository *Repository) Place(placement Placement) error {
	return savePlacement(repository.database, placement)
}

// removePlacement takes a task out of the factory.
func (repository *Repository) removePlacement(taskID string) error {
	if _, err := repository.database.Exec(`DELETE FROM workflow_placements WHERE task_id = ?`, taskID); err != nil {
		return fmt.Errorf("taking the task out of the factory: %w", err)
	}
	return nil
}

func (repository *Repository) placementOf(taskID string) (Placement, bool, error) {
	placement := Placement{TaskID: taskID}
	err := repository.database.QueryRow(`SELECT workflow_id, stage_id, owner FROM workflow_placements WHERE task_id = ?`, taskID).
		Scan(&placement.WorkflowID, &placement.StageID, &placement.Owner)
	if errors.Is(err, sql.ErrNoRows) {
		return Placement{}, false, nil
	}
	if err != nil {
		return Placement{}, false, fmt.Errorf("reading the place of the task: %w", err)
	}
	return placement, true, nil
}

// pullRequestState returns the last state read of the pull request of a task,
// and whether it was ever read.
func (repository *Repository) pullRequestState(taskID string) (string, bool, error) {
	var state string
	err := repository.database.QueryRow(`SELECT state FROM workflow_pull_requests WHERE task_id = ?`, taskID).Scan(&state)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("reading the state of the pull request: %w", err)
	}
	return state, true, nil
}

func (repository *Repository) savePullRequestState(taskID string, state string) error {
	_, err := repository.database.Exec(`INSERT INTO workflow_pull_requests (task_id, state) VALUES (?, ?)
		ON CONFLICT (task_id) DO UPDATE SET state = excluded.state, opened_in = ''`, taskID, state)
	if err != nil {
		return fmt.Errorf("saving the state of the pull request: %w", err)
	}
	return nil
}

// openedIn returns the stage a task was in when its pull request opened while
// its agent worked, empty when no opening waits for the end of the turn.
func (repository *Repository) openedIn(taskID string) (string, error) {
	var stageID string
	err := repository.database.QueryRow(`SELECT opened_in FROM workflow_pull_requests WHERE task_id = ?`, taskID).Scan(&stageID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("reading where the pull request opened: %w", err)
	}
	return stageID, nil
}

func (repository *Repository) saveOpenedIn(taskID string, stageID string) error {
	if _, err := repository.database.Exec(`UPDATE workflow_pull_requests SET opened_in = ? WHERE task_id = ?`, stageID, taskID); err != nil {
		return fmt.Errorf("saving where the pull request opened: %w", err)
	}
	return nil
}

// agent returns how the agent of a task runs, and whether a stage changed it.
func (repository *Repository) agent(taskID string) (taskAgent, bool, error) {
	var own, current string
	err := repository.database.QueryRow(`SELECT own, current FROM workflow_agents WHERE task_id = ?`, taskID).Scan(&own, &current)
	if errors.Is(err, sql.ErrNoRows) {
		return taskAgent{}, false, nil
	}
	if err != nil {
		return taskAgent{}, false, fmt.Errorf("reading the agent of the task: %w", err)
	}
	var agent taskAgent
	if err := errors.Join(json.Unmarshal([]byte(own), &agent.own), json.Unmarshal([]byte(current), &agent.current)); err != nil {
		return taskAgent{}, false, fmt.Errorf("reading the agent of the task: %w", err)
	}
	return agent, true, nil
}

func (repository *Repository) saveAgent(taskID string, agent taskAgent) error {
	own, ownErr := json.Marshal(agent.own)
	current, currentErr := json.Marshal(agent.current)
	if err := errors.Join(ownErr, currentErr); err != nil {
		return fmt.Errorf("writing the agent of the task: %w", err)
	}
	_, err := repository.database.Exec(`INSERT INTO workflow_agents (task_id, own, current) VALUES (?, ?, ?)
		ON CONFLICT (task_id) DO UPDATE SET own = excluded.own, current = excluded.current`, taskID, string(own), string(current))
	if err != nil {
		return fmt.Errorf("saving the agent of the task: %w", err)
	}
	return nil
}

type row interface {
	Scan(destinations ...any) error
}

// scan reads the columns of a workflow, then others.
func scan(source row, others ...any) (Workflow, error) {
	var workflow Workflow
	var stages, links, input, createdAt string
	columns := []any{&workflow.ID, &workflow.Name, &workflow.Icon, &stages, &links, &input, &createdAt}
	if err := source.Scan(append(columns, others...)...); err != nil {
		return Workflow{}, err
	}
	if err := json.Unmarshal([]byte(stages), &workflow.Stages); err != nil {
		return Workflow{}, fmt.Errorf("reading the stages: %w", err)
	}
	if err := json.Unmarshal([]byte(links), &workflow.Links); err != nil {
		return Workflow{}, fmt.Errorf("reading the links: %w", err)
	}
	var err error
	if workflow.Input, err = decodeInput(input); err != nil {
		return Workflow{}, err
	}
	workflow.CreatedAt = database.ParseTime(createdAt)
	return workflow, nil
}
