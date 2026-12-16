package usage

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/database"
)

// MergedPullRequest is the pull request a task merged.
type MergedPullRequest struct {
	Number   int       `json:"number"`
	URL      string    `json:"url"`
	MergedAt time.Time `json:"mergedAt"`
}

// TaskLabel tells what a task was, even once it is removed.
type TaskLabel struct {
	Title string `json:"title"`
	// Main tells the workspace of a project folder, or of a bot, where
	// unrelated work adds up.
	Main bool `json:"main"`
	// PullRequest is nil while the task merged none.
	PullRequest *MergedPullRequest `json:"pullRequest"`
}

// ledgerConversation is where a conversation was held, and why.
type ledgerConversation struct {
	taskID string
	work   domain.AgentWork
}

// Ledger tells which task each conversation belongs to and what the tasks
// merged, for the cost of each task. The database fills the conversations
// itself as the sessions change.
type Ledger struct {
	database *sql.DB
}

// NewLedger returns a ledger backed by the database.
func NewLedger(connection *sql.DB) *Ledger {
	return &Ledger{database: connection}
}

// RecordMerge notes the pull request a task merged. Only a worktree counts,
// and only a merge that came after it was created: its branch may carry the
// name of an older one.
func (ledger *Ledger) RecordMerge(taskID string, pullRequest MergedPullRequest) error {
	mergedAt := database.FormatTime(pullRequest.MergedAt)
	_, err := ledger.database.Exec(`INSERT INTO merged_pull_requests (task_id, number, url, merged_at)
		SELECT id, ?, ?, ? FROM tasks WHERE id = ? AND kind = ? AND julianday(created_at) <= julianday(?)
		ON CONFLICT (task_id) DO UPDATE SET number = excluded.number, url = excluded.url, merged_at = excluded.merged_at`,
		pullRequest.Number, pullRequest.URL, mergedAt, taskID, string(domain.TaskKindWorktree), mergedAt)
	if err != nil {
		return fmt.Errorf("recording the merged pull request: %w", err)
	}
	return nil
}

// conversations returns every conversation known, by its identifier.
func (ledger *Ledger) conversations() (map[string]ledgerConversation, error) {
	rows, err := ledger.database.Query(`SELECT conversation, task_id, work FROM task_conversations`)
	if err != nil {
		return nil, fmt.Errorf("reading the conversations of the tasks: %w", err)
	}
	defer rows.Close()
	conversations := map[string]ledgerConversation{}
	for rows.Next() {
		var identifier, taskID, work string
		if err := rows.Scan(&identifier, &taskID, &work); err != nil {
			return nil, fmt.Errorf("reading the conversations of the tasks: %w", err)
		}
		conversations[identifier] = ledgerConversation{taskID: taskID, work: domain.AgentWork(work)}
	}
	return conversations, rows.Err()
}

// conversationsOf returns the identifiers of the conversations of a task.
func (ledger *Ledger) conversationsOf(taskID string) ([]string, error) {
	rows, err := ledger.database.Query(`SELECT conversation FROM task_conversations WHERE task_id = ?`, taskID)
	if err != nil {
		return nil, fmt.Errorf("reading the conversations of a task: %w", err)
	}
	defer rows.Close()
	identifiers := []string{}
	for rows.Next() {
		var identifier string
		if err := rows.Scan(&identifier); err != nil {
			return nil, fmt.Errorf("reading the conversations of a task: %w", err)
		}
		identifiers = append(identifiers, identifier)
	}
	return identifiers, rows.Err()
}

// tasks returns the label of every task that held a conversation.
func (ledger *Ledger) tasks() (map[string]TaskLabel, error) {
	rows, err := ledger.database.Query(`SELECT named.id, named.title, named.kind,
			COALESCE(merged.number, 0), COALESCE(merged.url, ''), COALESCE(merged.merged_at, '')
		FROM (SELECT id, title, kind FROM tasks
			UNION ALL SELECT id, title, kind FROM removed_tasks WHERE id NOT IN (SELECT id FROM tasks)) AS named
		LEFT JOIN merged_pull_requests AS merged ON merged.task_id = named.id
		WHERE named.id IN (SELECT task_id FROM task_conversations)`)
	if err != nil {
		return nil, fmt.Errorf("reading the tasks of the conversations: %w", err)
	}
	defer rows.Close()
	labels := map[string]TaskLabel{}
	for rows.Next() {
		var identifier, kind, mergedAt string
		var label TaskLabel
		var pullRequest MergedPullRequest
		if err := rows.Scan(&identifier, &label.Title, &kind, &pullRequest.Number, &pullRequest.URL, &mergedAt); err != nil {
			return nil, fmt.Errorf("reading the tasks of the conversations: %w", err)
		}
		label.Main = kind == string(domain.TaskKindMain)
		if mergedAt != "" {
			pullRequest.MergedAt = database.ParseTime(mergedAt)
			label.PullRequest = &pullRequest
		}
		labels[identifier] = label
	}
	return labels, rows.Err()
}

// UseLedger lets the token history and the budgets tell the task of each
// conversation.
func UseLedger(service *Service, ledger *Ledger) {
	service.ledger = ledger
}

// labelTasks tells the task of each conversation of a history.
func (ledger *Ledger) labelTasks(history *TokenHistory) error {
	conversations, err := ledger.conversations()
	if err != nil {
		return err
	}
	tasks, err := ledger.tasks()
	if err != nil {
		return err
	}
	for identifier, label := range history.Labels {
		if conversation, found := conversations[identifier]; found {
			label.TaskID, label.Work = conversation.taskID, conversation.work
			history.Labels[identifier] = label
		}
	}
	history.Tasks = tasks
	return nil
}
