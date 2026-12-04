package cli

// mcpTool describes a tool to MCP clients.
type mcpTool struct {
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
)

var mcpTools = []mcpTool{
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
