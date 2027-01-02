package cli

import "github.com/overdrive-app/overdrive/src/domain"

// defaultLogLines is how many of the latest lines `app logs` prints.
const defaultLogLines = 200

func (operation *commands) runApplication(current *call) (any, error) {
	command := current.takeCommand()
	replace := current.flags.Bool("save", false, "")
	outside := current.flags.Bool("outside-sandbox", false, "")
	reason := current.flags.String("reason", "", "")
	if err := current.parse(0); err != nil {
		return nil, err
	}
	if *replace && command == "" {
		return nil, usage("app run --save: give the command after --")
	}
	task, err := operation.applicationTask(current)
	if err != nil {
		return nil, err
	}
	if *outside {
		if err := requireProof(current); err != nil {
			return nil, err
		}
	}
	return operation.ports.Application.Run(current.operationContext, ApplicationStart{
		Task: task, Caller: current.caller, Command: command, Directory: current.invocation.WorkingDirectory,
		Replace: *replace, Outside: *outside, Reason: *reason,
	})
}

func (operation *commands) showApplicationLogs(current *call) (any, error) {
	lines := current.flags.Int("lines", defaultLogLines, "")
	if err := current.parse(0); err != nil {
		return nil, err
	}
	if *lines <= 0 {
		return nil, usage("app logs: --lines must be positive")
	}
	task, err := operation.applicationTask(current)
	if err != nil {
		return nil, err
	}
	return operation.ports.Application.Logs(task.ID, *lines)
}

func (operation *commands) stopApplication(current *call) (any, error) {
	if err := current.parse(0); err != nil {
		return nil, err
	}
	task, err := operation.applicationTask(current)
	if err != nil {
		return nil, err
	}
	if err := operation.ports.Application.Stop(task.ID); err != nil {
		return nil, err
	}
	return done{OK: true}, nil
}

// applicationTask is the task of the agent running the command: an agent
// runs the application of its own workspace only.
func (operation *commands) applicationTask(current *call) (domain.Task, error) {
	if current.invocation.TaskID == "" {
		return domain.Task{}, usage(current.name + ": run it from the agent of a task")
	}
	return operation.findTask(current, current.invocation.TaskID)
}
