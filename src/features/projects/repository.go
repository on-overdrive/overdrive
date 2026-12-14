package projects

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
	"github.com/overdrive-app/overdrive/src/shared/pathidentity"
)

// Repository stores the registered projects.
type Repository struct {
	database *sql.DB
}

// NewRepository returns a repository backed by the database.
func NewRepository(database *sql.DB) *Repository {
	return &Repository{database: database}
}

// List returns every project, ordered by name.
func (repository *Repository) List() ([]domain.Project, error) {
	rows, err := repository.database.Query(`SELECT id, name, path, base_branch, git_repository, position, pinned, hidden, avatar_color, avatar_letter, created_at FROM projects ORDER BY pinned DESC, position, name COLLATE NOCASE`)
	if err != nil {
		return nil, fmt.Errorf("listing projects: %w", err)
	}
	defer rows.Close()

	projects := []domain.Project{}
	for rows.Next() {
		project, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		projects = append(projects, project)
	}
	return projects, rows.Err()
}

// Find returns the project with the identifier.
func (repository *Repository) Find(projectID string) (domain.Project, error) {
	row := repository.database.QueryRow(`SELECT id, name, path, base_branch, git_repository, position, pinned, hidden, avatar_color, avatar_letter, created_at FROM projects WHERE id = ?`, projectID)
	project, err := scanProject(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Project{}, failures.New(failures.KindNotFound, "project not found")
	}
	return project, err
}

// FindByPath returns the project registered at the path, if any, however the
// path is written: Windows ignores its case. The exact path comes first, for
// users who registered a folder twice.
func (repository *Repository) FindByPath(path string) (domain.Project, bool, error) {
	row := repository.database.QueryRow(`SELECT id, name, path, base_branch, git_repository, position, pinned, hidden, avatar_color, avatar_letter, created_at FROM projects WHERE path = ?`, path)
	project, err := scanProject(row)
	if errors.Is(err, sql.ErrNoRows) {
		return repository.findBySamePath(path)
	}
	return project, err == nil, err
}

func (repository *Repository) findBySamePath(path string) (domain.Project, bool, error) {
	projects, err := repository.List()
	if err != nil {
		return domain.Project{}, false, err
	}
	for _, project := range projects {
		if pathidentity.Same(project.Path, path) {
			return project, true, nil
		}
	}
	return domain.Project{}, false, nil
}

// Save inserts or updates a project.
func (repository *Repository) Save(project domain.Project) error {
	_, err := repository.database.Exec(`
		INSERT INTO projects (id, name, path, base_branch, git_repository, position, pinned, hidden, avatar_color, avatar_letter, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET name = excluded.name, base_branch = excluded.base_branch, git_repository = excluded.git_repository,
			position = excluded.position, pinned = excluded.pinned, hidden = excluded.hidden,
			avatar_color = excluded.avatar_color, avatar_letter = excluded.avatar_letter`,
		project.ID, project.Name, project.Path, project.BaseBranch, project.GitRepository,
		project.Position, project.Pinned, project.Hidden, project.AvatarColor, project.AvatarLetter,
		project.CreatedAt.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return fmt.Errorf("saving project %s: %w", project.Name, err)
	}
	return nil
}

// NextPosition returns the position after the last project.
func (repository *Repository) NextPosition() (int, error) {
	var position int
	err := repository.database.QueryRow(`SELECT COALESCE(MAX(position), -1) + 1 FROM projects`).Scan(&position)
	return position, err
}

// Reorder gives the projects the positions of their order in the list.
func (repository *Repository) Reorder(projectIDs []string) error {
	transaction, err := repository.database.Begin()
	if err != nil {
		return err
	}
	defer transaction.Rollback()
	for position, projectID := range projectIDs {
		if _, err := transaction.Exec(`UPDATE projects SET position = ? WHERE id = ?`, position, projectID); err != nil {
			return fmt.Errorf("reordering the projects: %w", err)
		}
	}
	return transaction.Commit()
}

// Delete removes a project and, through the foreign keys, its tasks.
func (repository *Repository) Delete(projectID string) error {
	if _, err := repository.database.Exec(`DELETE FROM projects WHERE id = ?`, projectID); err != nil {
		return fmt.Errorf("deleting project: %w", err)
	}
	return nil
}

type scanner interface {
	Scan(destinations ...any) error
}

func scanProject(row scanner) (domain.Project, error) {
	var project domain.Project
	var createdAt string
	if err := row.Scan(&project.ID, &project.Name, &project.Path, &project.BaseBranch, &project.GitRepository,
		&project.Position, &project.Pinned, &project.Hidden, &project.AvatarColor, &project.AvatarLetter, &createdAt); err != nil {
		return domain.Project{}, err
	}
	project.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdAt)
	return project, nil
}
