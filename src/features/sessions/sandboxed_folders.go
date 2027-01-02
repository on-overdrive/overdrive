package sessions

import (
	"fmt"

	"github.com/overdrive-app/overdrive/src/domain"
)

// noteSandbox remembers the project of a session that runs in a sandbox. It
// comes before the session, so that an agent never runs without it.
func (repository *Repository) noteSandbox(session domain.AgentSession) error {
	if session.Sandbox != domain.SandboxChoiceOn {
		return nil
	}
	_, err := repository.database.Exec(`INSERT OR IGNORE INTO sandboxed_projects (project_id) SELECT project_id FROM tasks WHERE id = ?`, session.TaskID)
	if err != nil {
		return fmt.Errorf("noting the sandbox of the agent session: %w", err)
	}
	return nil
}

// SandboxedFolders returns the checkouts of the projects where an agent ran in
// a sandbox: it could write to the repository they all share.
func (repository *Repository) SandboxedFolders() ([]string, error) {
	rows, err := repository.database.Query(`
		SELECT path FROM projects WHERE id IN (SELECT project_id FROM sandboxed_projects)
		UNION
		SELECT worktree_path FROM tasks WHERE worktree_path != '' AND project_id IN (SELECT project_id FROM sandboxed_projects)`)
	if err != nil {
		return nil, fmt.Errorf("listing the folders of sandboxed agents: %w", err)
	}
	defer rows.Close()

	folders := []string{}
	for rows.Next() {
		var folder string
		if err := rows.Scan(&folder); err != nil {
			return nil, err
		}
		folders = append(folders, folder)
	}
	return folders, rows.Err()
}

// Sandboxed tells whether an agent ever ran in a sandbox in a project, or in
// any when it is not named.
func (repository *Repository) Sandboxed(projectID string) (bool, error) {
	var count int
	err := repository.database.QueryRow(`SELECT COUNT(*) FROM sandboxed_projects WHERE project_id = ? OR ? = ''`, projectID, projectID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("reading which projects had sandboxed agents: %w", err)
	}
	return count > 0, nil
}
