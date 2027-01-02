package cli

import (
	"context"
	"flag"
	"io"
	"slices"
	"strings"
)

// commands runs invocations against the ports.
type commands struct {
	ports   Ports
	waiting waitTiming
}

func newCommands(ports Ports) *commands {
	return &commands{ports: ports, waiting: defaultWaitTiming}
}

// definition is one `overdrive <group> <action>` command.
type definition struct {
	group  string
	action string
	run    func(*commands, *call) (any, error)
}

var definitions = []definition{
	{"project", "list", (*commands).listProjects},
	{"project", "add", (*commands).addProject},
	{"agent", "list", (*commands).listAgents},
	{"task", "list", (*commands).listTasks},
	{"task", "show", (*commands).showTask},
	{"task", "create", (*commands).createTask},
	{"task", "start", (*commands).startTask},
	{"task", "resume", (*commands).resumeTask},
	{"task", "stop", (*commands).stopTask},
	{"task", "agents", (*commands).listTaskAgents},
	{"task", "read", (*commands).readTaskAgent},
	{"task", "wait", (*commands).waitForTaskAgent},
	{"task", "send", (*commands).sendToTaskAgent},
	{"task", "interrupt", (*commands).interruptTaskAgent},
	{"task", "rename", (*commands).renameTask},
	{"task", "delete", (*commands).deleteTask},
	{"team", "show", (*commands).showTeam},
	{"team", "signal", (*commands).raiseTeamSignal},
	{"team", "wait", (*commands).waitForTeamSignal},
	{"stage", "show", (*commands).showStage},
	{"stage", "finish", (*commands).finishStage},
	{"stage", "move", (*commands).moveToStage},
	{"review", "board", (*commands).showPullRequestBoard},
	{"review", "show", (*commands).showReview},
	{"app", "run", (*commands).runApplication},
	{"app", "logs", (*commands).showApplicationLogs},
	{"app", "stop", (*commands).stopApplication},
	{"worktree", "list", (*commands).listWorktrees},
	{"worktree", "branches", (*commands).listBranches},
	{"worktree", "create", (*commands).createWorktree},
	{"worktree", "status", (*commands).showWorktreeState},
	{"worktree", "restore", (*commands).restoreWorktree},
	{"worktree", "delete", (*commands).deleteTask},
	{"schedule", "list", (*commands).listSchedules},
	{"schedule", "create", (*commands).createSchedule},
	{"schedule", "update", (*commands).updateSchedule},
	{"schedule", "enable", (*commands).enableSchedule},
	{"schedule", "disable", (*commands).disableSchedule},
	{"schedule", "run", (*commands).runSchedule},
	{"schedule", "delete", (*commands).deleteSchedule},
	{"worktree-hook", "show", (*commands).showWorktreeHooks},
	{"worktree-hook", "set", (*commands).setWorktreeHook},
	{"worktree-hook", "clear", (*commands).clearWorktreeHook},
	{"sandbox", "run", (*commands).runOutsideSandbox},
	{"ssh", "list", (*commands).listSSHConnections},
	{"ssh", "run", (*commands).runOverSSH},
	{"ssh", "upload", (*commands).uploadOverSSH},
	{"ssh", "download", (*commands).downloadOverSSH},
	{"ssh", "forward", (*commands).forwardOverSSH},
	{"ssh", "tunnels", (*commands).listSSHTunnels},
	{"ssh", "close-tunnel", (*commands).closeSSHTunnel},
	{"bot", "list", (*commands).listBots},
	{"bot", "send", (*commands).sendToBot},
	{"bot", "react", (*commands).reactAsBot},
	{"bot", "tell", (*commands).tellAsBot},
}

// usageError is a command typed wrong.
type usageError struct {
	message string
}

func (err usageError) Error() string {
	return err.message
}

func usage(message string) error {
	return usageError{message: message}
}

// done is the result of a command with nothing to show.
type done struct {
	OK bool `json:"ok"`
}

// call is one invocation being parsed: its flags, then its positionals.
type call struct {
	operationContext context.Context
	invocation       Invocation
	caller           Caller
	name             string
	flags            *flag.FlagSet
	remaining        []string
	positionals      []string
}

func (operation *commands) run(operationContext context.Context, invocation Invocation) (any, error) {
	if len(invocation.Arguments) < 2 {
		return nil, usage("give a command and an action, such as `task list`")
	}
	group, action := invocation.Arguments[0], invocation.Arguments[1]
	position := slices.IndexFunc(definitions, func(candidate definition) bool {
		return candidate.group == group && candidate.action == action
	})
	if position < 0 {
		return nil, usage("unknown command " + group + " " + action)
	}
	caller, err := operation.ports.Callers.Identify(Claim{Proof: invocation.Proof, TaskID: invocation.TaskID, AgentID: invocation.AgentID})
	if err != nil {
		return nil, err
	}
	invocation.Proof, invocation.TaskID, invocation.AgentID = "", caller.TaskID, caller.AgentID
	flags := flag.NewFlagSet(group+" "+action, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	result, err := definitions[position].run(operation, &call{
		operationContext: operationContext,
		invocation:       invocation,
		caller:           caller,
		name:             flags.Name(),
		flags:            flags,
		remaining:        invocation.Arguments[2:],
	})
	if operation.ports.Activity != nil {
		operation.ports.Activity.Observe(invocation, result, err)
	}
	return result, err
}

// parse reads the declared flags, which may come before or after the
// positional arguments, and accepts at most the given number of those.
func (current *call) parse(maximumPositionals int) error {
	remaining := current.remaining
	for {
		if err := current.flags.Parse(remaining); err != nil {
			return usage(current.name + ": " + err.Error())
		}
		remaining = current.flags.Args()
		if len(remaining) == 0 {
			break
		}
		current.positionals = append(current.positionals, remaining[0])
		remaining = remaining[1:]
	}
	if len(current.positionals) > maximumPositionals {
		return usage(current.name + ": unexpected argument " + current.positionals[maximumPositionals])
	}
	return nil
}

// positional returns the argument at the index, or an empty string.
func (current *call) positional(index int) string {
	if index < len(current.positionals) {
		return current.positionals[index]
	}
	return ""
}

// given reports whether the flag was typed, even with an empty value.
func (current *call) given(name string) bool {
	found := false
	current.flags.Visit(func(visited *flag.Flag) { found = found || visited.Name == name })
	return found
}

// text resolves a value that may be read from the standard input.
func (current *call) text(value string) string {
	if value == standardInputMarker {
		return strings.TrimRight(current.invocation.StandardInput, "\n")
	}
	return value
}
