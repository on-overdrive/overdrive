package projects

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

const groupColumns = "id, name, color, position, pinned, created_at"

// Groups returns every group, pinned ones first.
func (repository *Repository) Groups() ([]domain.ProjectGroup, error) {
	rows, err := repository.database.Query(`SELECT ` + groupColumns + ` FROM project_groups ORDER BY pinned DESC, position, name`)
	if err != nil {
		return nil, fmt.Errorf("listing project groups: %w", err)
	}
	defer rows.Close()

	groups := []domain.ProjectGroup{}
	for rows.Next() {
		group, err := scanGroup(rows)
		if err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}
	return groups, rows.Err()
}

// FindGroup returns the group with the identifier.
func (repository *Repository) FindGroup(groupID string) (domain.ProjectGroup, error) {
	group, err := scanGroup(repository.database.QueryRow(`SELECT `+groupColumns+` FROM project_groups WHERE id = ?`, groupID))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ProjectGroup{}, failures.New(failures.KindNotFound, "group not found")
	}
	return group, err
}

// FindGroupByName returns the group with the name, whatever its case.
func (repository *Repository) FindGroupByName(name string) (domain.ProjectGroup, bool, error) {
	group, err := scanGroup(repository.database.QueryRow(`SELECT `+groupColumns+` FROM project_groups WHERE name = ?`, name))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ProjectGroup{}, false, nil
	}
	return group, err == nil, err
}

// SaveGroup inserts or updates a group.
func (repository *Repository) SaveGroup(group domain.ProjectGroup) error {
	_, err := repository.database.Exec(`
		INSERT INTO project_groups (`+groupColumns+`) VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET name = excluded.name, color = excluded.color, position = excluded.position, pinned = excluded.pinned`,
		group.ID, group.Name, group.Color, group.Position, group.Pinned, group.CreatedAt.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return fmt.Errorf("saving group %s: %w", group.Name, err)
	}
	return nil
}

// DeleteGroup removes a group; its projects become ungrouped through the
// foreign key.
func (repository *Repository) DeleteGroup(groupID string) error {
	if _, err := repository.database.Exec(`DELETE FROM project_groups WHERE id = ?`, groupID); err != nil {
		return fmt.Errorf("deleting group: %w", err)
	}
	return nil
}

func scanGroup(row scanner) (domain.ProjectGroup, error) {
	var group domain.ProjectGroup
	var createdAt string
	if err := row.Scan(&group.ID, &group.Name, &group.Color, &group.Position, &group.Pinned, &createdAt); err != nil {
		return domain.ProjectGroup{}, err
	}
	group.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdAt)
	return group, nil
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}

// Groups returns every group, pinned ones first.
func (service *Service) Groups() ([]domain.ProjectGroup, error) {
	return service.repository.Groups()
}

// CreateGroup adds a group after the last group or project.
func (service *Service) CreateGroup(name string, color string) (domain.ProjectGroup, error) {
	group := domain.ProjectGroup{ID: domain.NewIdentifier(), CreatedAt: time.Now()}
	if err := service.describeGroup(&group, name, color); err != nil {
		return domain.ProjectGroup{}, err
	}
	position, err := service.repository.NextPosition()
	if err != nil {
		return domain.ProjectGroup{}, err
	}
	group.Position = position
	return group, service.repository.SaveGroup(group)
}

// UpdateGroup renames a group and recolors it.
func (service *Service) UpdateGroup(groupID string, name string, color string) (domain.ProjectGroup, error) {
	group, err := service.repository.FindGroup(groupID)
	if err != nil {
		return domain.ProjectGroup{}, err
	}
	if err := service.describeGroup(&group, name, color); err != nil {
		return domain.ProjectGroup{}, err
	}
	return group, service.repository.SaveGroup(group)
}

// SetGroupPinned keeps a group at the top of the sidebar, or releases it.
func (service *Service) SetGroupPinned(groupID string, pinned bool) (domain.ProjectGroup, error) {
	group, err := service.repository.FindGroup(groupID)
	if err != nil {
		return domain.ProjectGroup{}, err
	}
	group.Pinned = pinned
	return group, service.repository.SaveGroup(group)
}

// DeleteGroup removes a group; its projects stay, ungrouped, where they were.
func (service *Service) DeleteGroup(groupID string) error {
	return service.repository.DeleteGroup(groupID)
}

// SetGroup moves a project into a group; an empty group identifier ungroups it.
func (service *Service) SetGroup(projectID string, groupID string) (domain.Project, error) {
	if groupID != "" {
		if _, err := service.repository.FindGroup(groupID); err != nil {
			return domain.Project{}, err
		}
	}
	return service.update(projectID, func(project *domain.Project) { project.GroupID = groupID })
}

// describeGroup validates the name and color and applies them to the group.
func (service *Service) describeGroup(group *domain.ProjectGroup, name string, color string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return failures.New(failures.KindInvalidInput, "name the group")
	}
	if err := domain.ValidateColor(color); err != nil {
		return err
	}
	existing, found, err := service.repository.FindGroupByName(name)
	if err != nil {
		return err
	}
	if found && existing.ID != group.ID {
		return failures.New(failures.KindConflict, "a group named "+name+" exists already")
	}
	group.Name = name
	group.Color = strings.ToLower(color)
	return nil
}
