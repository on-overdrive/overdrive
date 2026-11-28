package cli

import (
	"path/filepath"
	"strings"

	"github.com/overdrive-app/overdrive/src/domain"
	"github.com/overdrive-app/overdrive/src/shared/failures"
)

// minimumPrefixLength avoids matching an identifier by a letter or two.
const minimumPrefixLength = 4

// matchReference returns the only candidate named by the reference: by its
// identifier, else by one of its names, else by the start of its identifier.
func matchReference[Candidate any](kind string, reference string, candidates []Candidate,
	identifier func(Candidate) string, names func(Candidate) []string) (Candidate, error) {
	var none Candidate
	var named, prefixed []Candidate
	for _, candidate := range candidates {
		if identifier(candidate) == reference {
			return candidate, nil
		}
		for _, name := range names(candidate) {
			if name != "" && name == reference {
				named = append(named, candidate)
				break
			}
		}
		if len(reference) >= minimumPrefixLength && strings.HasPrefix(identifier(candidate), reference) {
			prefixed = append(prefixed, candidate)
		}
	}
	matches := named
	if len(matches) == 0 {
		matches = prefixed
	}
	switch len(matches) {
	case 0:
		return none, failures.New(failures.KindNotFound, "no "+kind+" matches "+reference)
	case 1:
		return matches[0], nil
	default:
		return none, failures.New(failures.KindConflict, "several "+kind+"s match "+reference+": use the identifier")
	}
}

// findTask returns the task named by the reference, or the task of the agent
// running the command.
func (operation *commands) findTask(current *call, reference string) (domain.Task, error) {
	if reference == "" {
		reference = current.invocation.TaskID
	}
	if reference == "" {
		return domain.Task{}, usage(current.name + ": name a task")
	}
	tasks, err := operation.ports.Tasks.List()
	if err != nil {
		return domain.Task{}, err
	}
	return matchReference("task", reference, tasks,
		func(task domain.Task) string { return task.ID },
		// A main workspace is titled after the base branch in every project.
		func(task domain.Task) []string {
			if task.IsMain() {
				return nil
			}
			return []string{task.Title, task.Branch}
		})
}

// findProject returns the project named by the reference or, without one, the
// project of the agent's task or of the working directory.
func (operation *commands) findProject(current *call, reference string) (domain.Project, error) {
	projects, err := operation.ports.Projects.List()
	if err != nil {
		return domain.Project{}, err
	}
	if reference != "" {
		if !filepath.IsAbs(reference) && strings.ContainsRune(reference, filepath.Separator) || reference == "." {
			reference = filepath.Join(current.invocation.WorkingDirectory, reference)
		}
		return matchReference("project", reference, projects,
			func(project domain.Project) string { return project.ID },
			func(project domain.Project) []string { return []string{project.Name, project.Path} })
	}

	tasks, err := operation.ports.Tasks.List()
	if err != nil {
		return domain.Project{}, err
	}
	projectID := ""
	for _, task := range tasks {
		if task.ID == current.invocation.TaskID {
			projectID = task.ProjectID
		}
	}
	if projectID == "" {
		projectID = projectContaining(current.invocation.WorkingDirectory, projects, tasks)
	}
	for _, project := range projects {
		if project.ID == projectID {
			return project, nil
		}
	}
	return domain.Project{}, usage(current.name + ": name a project with --project")
}

// projectContaining returns the project whose folder or worktree holds the
// directory, the deepest one when several do.
func projectContaining(directory string, projects []domain.Project, tasks []domain.Task) string {
	directory = resolveLinks(directory)
	projectID, depth := "", 0
	consider := func(folder string, candidate string) {
		if folder == "" {
			return
		}
		folder = resolveLinks(folder)
		relative, err := filepath.Rel(folder, directory)
		if err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) && len(folder) > depth {
			projectID, depth = candidate, len(folder)
		}
	}
	for _, project := range projects {
		consider(project.Path, project.ID)
	}
	for _, task := range tasks {
		consider(task.WorktreePath, task.ProjectID)
	}
	return projectID
}

func resolveLinks(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}
