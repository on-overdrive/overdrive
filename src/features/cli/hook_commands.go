package cli

import "strings"

func (operation *commands) showWorktreeHooks(current *call) (any, error) {
	if err := current.parse(0); err != nil {
		return nil, err
	}
	return operation.ports.Hooks.WorktreeHooks()
}

func (operation *commands) setWorktreeHook(current *call) (any, error) {
	project := current.flags.String("project", "", "")
	global := current.flags.Bool("global", false, "")
	if err := current.parse(1); err != nil {
		return nil, err
	}
	script := current.text(current.positional(0))
	if strings.TrimSpace(script) == "" {
		return nil, usage("worktree-hook set: give the script, or - to read it from the standard input")
	}
	return operation.saveWorktreeHook(current, *project, *global, script)
}

func (operation *commands) clearWorktreeHook(current *call) (any, error) {
	project := current.flags.String("project", "", "")
	global := current.flags.Bool("global", false, "")
	if err := current.parse(0); err != nil {
		return nil, err
	}
	return operation.saveWorktreeHook(current, *project, *global, "")
}

func (operation *commands) saveWorktreeHook(current *call, project string, global bool, script string) (any, error) {
	if global && project != "" {
		return nil, usage(current.name + ": choose --global or --project")
	}
	question := Question{Action: actionGlobalHook, Detail: script}
	if !global {
		found, err := operation.findProject(current, project)
		if err != nil {
			return nil, err
		}
		question = Question{Action: actionHook, Subject: found.Name, ProjectID: found.ID, Detail: script}
	}
	// Removing a hook runs nothing.
	if script != "" {
		if err := operation.askWhenConfined(current, question); err != nil {
			return nil, err
		}
	}
	return done{OK: true}, operation.ports.Hooks.SetWorktreeHook(question.ProjectID, script)
}
