package cli

import "slices"

// MCPTool describes a tool to MCP clients.
type MCPTool struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

func stringProperty(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func integerProperty(description string) map[string]any {
	return map[string]any{"type": "integer", "description": description}
}

func booleanProperty(description string) map[string]any {
	return map[string]any{"type": "boolean", "description": description}
}

func objectSchema(properties map[string]any, required ...string) map[string]any {
	if required == nil {
		required = []string{}
	}
	return map[string]any{"type": "object", "properties": properties, "required": required}
}

var (
	connectionProperty = stringProperty("Name of the connection, from ssh_list_connections.")
	reasonProperty     = stringProperty("Why you need it, shown to the user who decides.")
	signalProperty     = stringProperty("Name the team agreed on, such as client-generated.")
	taskProperty       = stringProperty("Identifier, start of one, or title of a task; your own task when omitted.")
	terminalProperty   = stringProperty("Terminal of the agent, when several run in the task.")
)

// LeftOutToolsVariable names the environment variable that lists, separated
// by commas, the tools the user turned off.
const LeftOutToolsVariable = "OVERDRIVE_MCP_LEFT_OUT_TOOLS"

// Tools of the workflow of the user.
const (
	toolStageShow   = "stage_show"
	toolStageFinish = "stage_finish"
	toolStageMove   = "stage_move"
)

// StageTools names the tools that follow the workflow of the user, to leave
// out while the factory is off.
func StageTools() []string {
	return []string{toolStageShow, toolStageFinish, toolStageMove}
}

// MCPTools returns the tools the MCP server of Overdrive offers.
func MCPTools() []MCPTool {
	return slices.Clone(mcpTools)
}

var mcpTools = []MCPTool{
	{
		Name: "pull_requests_list",
		Description: "Lists the open pull requests of the user on the connected forges (GitHub, GitLab, Gitea): the ones " +
			"they wrote and the ones they are asked to review, with their checks, reviewers and conflicts.",
		InputSchema: objectSchema(map[string]any{}),
	},
	{
		Name: "pull_request_status",
		Description: "Tells where the branch of a task stands: its pull request, its comments and its builds " +
			"(CI, Jenkins, Sonar quality gate).",
		InputSchema: objectSchema(map[string]any{"task": taskProperty}),
	},
	{
		Name:        "project_list",
		Description: "Lists the projects of Overdrive.",
		InputSchema: objectSchema(map[string]any{}),
	},
	{
		Name:        "task_list",
		Description: "Lists the tasks of Overdrive, each an agent in its own worktree and branch.",
		InputSchema: objectSchema(map[string]any{"project": stringProperty("Project identifier or name; every project when omitted.")}),
	},
	{
		Name:        "task_show",
		Description: "Shows a task: its project, branch, worktree and status.",
		InputSchema: objectSchema(map[string]any{"task": taskProperty}),
	},
	{
		Name: "task_create",
		Description: "Creates a task, with its worktree and branch, and starts an agent on the prompt. " +
			"It joins your team: you lead it, and Overdrive writes to you each time its agent ends its turn. " +
			"From a worktree, a task in another project works on your branch.",
		InputSchema: objectSchema(map[string]any{
			"title":   stringProperty("Title of the task."),
			"prompt":  stringProperty("What the agent of the task should do."),
			"project": stringProperty("Project identifier or name; the project of your task when omitted."),
			"agent":   stringProperty("Agent identifier, the default agent when omitted."),
			"model":   stringProperty("Model of the agent, such as sonnet; the one of the settings when omitted."),
			"effort":  stringProperty("Reasoning effort of the agent, such as low or high; the one of the settings when omitted."),
		}, "title", "prompt"),
	},
	{
		Name:        "task_read",
		Description: "Reads the latest messages of the agent of a task.",
		InputSchema: objectSchema(map[string]any{"task": taskProperty, "terminal": terminalProperty}),
	},
	{
		Name: "task_send",
		Description: "Writes a message to the agent of another task, or to another agent of yours, signed as you. Refused while it asks the user " +
			"for a permission or an answer.",
		InputSchema: objectSchema(map[string]any{
			"task":     stringProperty("Identifier, start of one, or title of the task."),
			"message":  stringProperty("The message."),
			"terminal": terminalProperty,
		}, "task", "message"),
	},
	{
		Name: "team_show",
		Description: "Shows the team of your task: the lead, the tasks it started with their worktrees " +
			"and statuses, who waits for what, and the signals raised.",
		InputSchema: objectSchema(map[string]any{"task": taskProperty}),
	},
	{
		Name: "team_signal",
		Description: "Tells your team that something others may wait for is ready, such as a generated client, or failed. " +
			"Overdrive writes to the agents that wait for it.",
		InputSchema: objectSchema(map[string]any{
			"signal":  signalProperty,
			"message": stringProperty("What the others need to use it: the version, the path, what changed, or the error."),
			"failed":  booleanProperty("True when it failed."),
		}, "signal"),
	},
	{
		Name: "team_wait",
		Description: "Waits for a signal of your team. Returns at once: with the signal when it was already raised, else with " +
			"willBeTold, and Overdrive writes to you once it is raised. Do what does not depend on it, then end your turn; do not poll.",
		InputSchema: objectSchema(map[string]any{
			"signal": signalProperty,
			"next":   booleanProperty("True to wait for it to be raised again, when you already used the one raised before."),
		}, "signal"),
	},
	{
		Name: toolStageShow,
		Description: "Tells the stage of a task in the workflow of the user, what its agent has to do there, and the stages " +
			"that may follow with their conditions.",
		InputSchema: objectSchema(map[string]any{"task": taskProperty}),
	},
	{
		Name: toolStageFinish,
		Description: "Tells that the work of the current stage of your task is done, and moves the task on. Call it before you end " +
			"your turn, only when the work is really done. The result holds the new stage and what to do now, " +
			"or tells that checks run first, or that the user has the pull request to merge.",
		InputSchema: objectSchema(map[string]any{
			"stage": stringProperty("Name of the stage whose work is done."),
			"next":  stringProperty("Name of the stage that follows; needed when several may."),
			"report": stringProperty("What you did, what you found and what is left, for the agent or the user of the next stage; " +
				"needed when that stage starts another conversation."),
		}, "stage"),
	},
	{
		Name: toolStageMove,
		Description: "Moves another task to a stage that follows its own, such as one you lead, and gives its agent the " +
			"instruction of that stage. Without a task, takes yours back from a stage of the user to one of yours, when they " +
			"ask for changes. To move your own task on, use stage_finish.",
		InputSchema: objectSchema(map[string]any{
			"task":  stringProperty("Identifier, start of one, or title of the task; your own when omitted."),
			"stage": stringProperty("Name of the stage."),
			"report": stringProperty("What the agent of that stage needs to know, such as the changes the user asked for; " +
				"needed when it goes on in another conversation."),
		}, "stage"),
	},
	{
		Name: "app_run",
		Description: "Runs the project of your task in its Run tab, where the user sees it, in place of its previous " +
			"run, and returns at once. When you work in a sandbox, so does the run: it reaches local ports only, and no Docker.",
		InputSchema: objectSchema(map[string]any{
			"command": stringProperty("Command to run; the run command of the project when omitted."),
			"outside_sandbox": booleanProperty("True to ask the user to let it run outside your sandbox, when the sandbox blocks " +
				"what it needs. The call waits for their answer."),
			"reason": stringProperty("With outside_sandbox, why, shown to the user who decides."),
		}),
	},
	{
		Name:        "app_logs",
		Description: "Returns the latest lines the run of your project printed, and whether it still runs.",
		InputSchema: objectSchema(map[string]any{"lines": integerProperty("How many lines, 200 when omitted.")}),
	},
	{
		Name:        "app_stop",
		Description: "Stops the run of your project.",
		InputSchema: objectSchema(map[string]any{}),
	},
	{
		Name: toolSandboxRun,
		Description: "Runs a shell command outside your sandbox, from your working directory, and returns its output, " +
			"errors and exit code. Use it when the sandbox blocks a command the work needs, such as one that writes " +
			"outside the worktree or uses Docker. Asks the user first, unless they already allowed this exact command; " +
			"the call waits for their answer. Ask for the smallest command that does the job, and do not ask again for " +
			"one they denied. Output before the last 256 KiB is cut.",
		InputSchema: objectSchema(map[string]any{
			"command":         stringProperty("The command, run by the shell of the user."),
			"reason":          reasonProperty,
			"timeout_seconds": integerProperty("Time limit, 120 seconds when omitted, at most 1800."),
		}, "command", "reason"),
	},
	{
		Name:        "ssh_list_connections",
		Description: "Lists the SSH connections the user saved in Overdrive, by name and description.",
		InputSchema: objectSchema(map[string]any{}),
	},
	{
		Name: "ssh_run",
		Description: "Runs a non-interactive shell command on the host of an SSH connection and returns its output, " +
			"errors and exit code. Asks the user first, unless they already allowed the connection; the call waits for " +
			"their answer. Output beyond 256 KiB is cut.",
		InputSchema: objectSchema(map[string]any{
			"connection":      connectionProperty,
			"command":         stringProperty("The command, run by the remote shell."),
			"reason":          reasonProperty,
			"timeout_seconds": integerProperty("Time limit, 120 seconds when omitted, at most 1800."),
		}, "connection", "command", "reason"),
	},
	{
		Name: "ssh_upload",
		Description: "Copies a file or folder of the worktree of your task to the host of an SSH connection, " +
			"once the user allows it.",
		InputSchema: objectSchema(map[string]any{
			"connection":  connectionProperty,
			"local_path":  stringProperty("Path inside your worktree, relative to your working directory or absolute."),
			"remote_path": stringProperty("Destination on the host."),
			"reason":      reasonProperty,
		}, "connection", "local_path", "remote_path", "reason"),
	},
	{
		Name: "ssh_download",
		Description: "Copies a file or folder of the host of an SSH connection into the worktree of your task, " +
			"once the user allows it.",
		InputSchema: objectSchema(map[string]any{
			"connection":  connectionProperty,
			"remote_path": stringProperty("Path on the host."),
			"local_path":  stringProperty("Destination inside your worktree, relative to your working directory or absolute."),
			"reason":      reasonProperty,
		}, "connection", "remote_path", "local_path", "reason"),
	},
	{
		Name: "ssh_forward_port",
		Description: "Forwards a port reachable from the host of an SSH connection to a port of 127.0.0.1, once the " +
			"user allows it, and returns the local port. The tunnel stays open until closed or the task ends.",
		InputSchema: objectSchema(map[string]any{
			"connection":  connectionProperty,
			"remote_port": integerProperty("The port to reach."),
			"remote_host": stringProperty("The machine with that port, seen from the host; localhost when omitted."),
			"reason":      reasonProperty,
		}, "connection", "remote_port", "reason"),
	},
	{
		Name:        "ssh_list_tunnels",
		Description: "Lists the tunnels your task opened with ssh_forward_port.",
		InputSchema: objectSchema(map[string]any{}),
	},
	{
		Name:        "ssh_close_tunnel",
		Description: "Closes a tunnel your task opened.",
		InputSchema: objectSchema(map[string]any{"tunnel_id": stringProperty("The id of the tunnel.")}, "tunnel_id"),
	},
}
