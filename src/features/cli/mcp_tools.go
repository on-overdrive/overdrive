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

func objectSchema(properties map[string]any, required ...string) map[string]any {
	if required == nil {
		required = []string{}
	}
	return map[string]any{"type": "object", "properties": properties, "required": required}
}

var (
	connectionProperty = stringProperty("Name of the connection, from ssh_list_connections.")
	reasonProperty     = stringProperty("Why you need it, shown to the user who decides.")
	taskProperty       = stringProperty("Identifier, start of one, or title of a task; your own task when omitted.")
)

// LeftOutToolsVariable names the environment variable that lists, separated
// by commas, the tools the user turned off.
const LeftOutToolsVariable = "OVERDRIVE_MCP_LEFT_OUT_TOOLS"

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
			"From your task, a task in another project works on your branch.",
		InputSchema: objectSchema(map[string]any{
			"title":   stringProperty("Title of the task."),
			"prompt":  stringProperty("What the agent of the task should do."),
			"project": stringProperty("Project identifier or name; the project of your task when omitted."),
			"agent":   stringProperty("Agent identifier, the default agent when omitted."),
		}, "title", "prompt"),
	},
	{
		Name:        "task_read",
		Description: "Reads the latest messages of the agent of a task.",
		InputSchema: objectSchema(map[string]any{"task": taskProperty}),
	},
	{
		Name: "task_send",
		Description: "Writes a message to the agent of another task, signed as you. Refused while it asks the user " +
			"for a permission or an answer.",
		InputSchema: objectSchema(map[string]any{
			"task":    stringProperty("Identifier, start of one, or title of the task."),
			"message": stringProperty("The message."),
		}, "task", "message"),
	},
	{
		Name: "app_run",
		Description: "Runs the project of your task in its Run tab, where the user sees it, in place of its previous " +
			"run, and returns at once.",
		InputSchema: objectSchema(map[string]any{"command": stringProperty("Command to run; the run command of the project when omitted.")}),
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
