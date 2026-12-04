# SSH connections

Agents can ask to use the SSH connections you save in Overdrive: run a
command on a host, copy files between their worktree and a host, or forward
a port the host reaches. Overdrive asks you first, runs the work with your
own `ssh` and `scp`, and gives the agent the result.

## Saving a connection

Open **Settings → SSH connections** and add a connection:

- **Name**: what agents call it, such as `prod-api`: letters, digits, dots,
  dashes and underscores.
- **Host**: a host name or address, or a `Host` of your `~/.ssh/config`.
- **User**, **Port** and **Key file**: optional. Empty fields leave the choice
  to your ssh configuration and your ssh agent.
- **Description**: what agents read to choose a connection.

**Test** connects to the host and runs nothing. Overdrive runs ssh in batch
mode: it never asks for a password or a passphrase, so use a key your ssh
agent holds, or one without a passphrase.

## Approvals

When an agent asks to use a connection, a card above the status bar shows
the task, what the agent wants to do (the command, the paths or the port)
and why. The agent waits for your answer:

- **Deny**: the request fails, and the agent is told so.
- **Allow once**: only this action.
- **For this task**: every action of this task on this connection, until
  the task is deleted.
- **Always for this project**: every action of every task of the project on
  this connection.

A request nobody answers in 10 minutes is denied. With the window in the
background, a notification tells you an agent is waiting. The settings list,
for each connection, the tasks and projects allowed without asking; remove
one to be asked again.

## How agents ask

Once a connection exists, Claude Code, Codex and OpenCode start with the
`overdrive` MCP server. Its tools are `ssh_list_connections`, `ssh_run`,
`ssh_upload`, `ssh_download`, `ssh_forward_port`, `ssh_list_tunnels` and
`ssh_close_tunnel`. Agents started earlier get them when they start again.
The context of each task names the connections, so other agents use the
command line instead:

```sh
"$OVERDRIVE_CLI" ssh list
"$OVERDRIVE_CLI" ssh run prod-api --reason "Read the error log" -- tail -n 100 /var/log/api.log
"$OVERDRIVE_CLI" ssh download prod-api /var/log/api.log logs/api.log
"$OVERDRIVE_CLI" ssh forward prod-api --remote-port 5432 --remote-host db.internal
```

Commands time out after 2 minutes unless they ask for more, up to 30, and
output is cut after 256 KiB. Local paths of copies must be inside the
worktree of the task. Tunnels listen on `127.0.0.1` only, appear in the
status bar, and close with their task or when Overdrive quits.

## Limits

The approvals are about consent and visibility, not a sandbox. Agents never
see your keys through Overdrive, but they run as you: an agent could still
run `ssh` itself with your configuration. Tell your agents to go through
Overdrive, and use the permission settings of your agents to block `ssh`
and `scp` where that matters.
