package cli

import "path/filepath"

func (operation *commands) listProjects(current *call) (any, error) {
	if err := current.parse(0); err != nil {
		return nil, err
	}
	return operation.ports.Projects.List()
}

func (operation *commands) addProject(current *call) (any, error) {
	if err := current.parse(1); err != nil {
		return nil, err
	}
	path := current.positional(0)
	if path == "" {
		return nil, usage("project add: give the folder to add")
	}
	// The application runs elsewhere: resolve against where it was typed.
	if !filepath.IsAbs(path) {
		path = filepath.Join(current.invocation.WorkingDirectory, path)
	}
	// Overdrive runs git there, with what the repository sets up.
	if err := operation.askWhenConfined(current, Question{Action: actionProject, Detail: path}); err != nil {
		return nil, err
	}
	return operation.ports.Projects.Add(path)
}

func (operation *commands) listAgents(current *call) (any, error) {
	if err := current.parse(0); err != nil {
		return nil, err
	}
	return operation.ports.Agents.List(), nil
}

func (operation *commands) listWorktrees(current *call) (any, error) {
	project := current.flags.String("project", "", "")
	if err := current.parse(0); err != nil {
		return nil, err
	}
	found, err := operation.findProject(current, *project)
	if err != nil {
		return nil, err
	}
	return operation.ports.Worktrees.List(found.Path)
}

func (operation *commands) listBranches(current *call) (any, error) {
	project := current.flags.String("project", "", "")
	if err := current.parse(0); err != nil {
		return nil, err
	}
	found, err := operation.findProject(current, *project)
	if err != nil {
		return nil, err
	}
	return operation.ports.Worktrees.Branches(found.Path)
}
