# Command line

Agents and scripts drive the running application with the `overdrive`
executable. `overdrive help` lists every command.

```sh
overdrive task create --title "Fix the login" --agent claude-code --prompt "Fix the login form"
overdrive worktree create --branch spike/cache
overdrive schedule create --title "Dependencies" --prompt "Update them" --agent claude-code --weekly mon --time 09:00
echo "npm install" | overdrive worktree-hook set -
```

Results are JSON on the standard output. Errors go to the standard error, with
exit code 1, or 2 for a command typed wrong.

Inside a terminal of Overdrive, `$OVERDRIVE_CLI` holds the path of the
executable, and its folder is on the `PATH`. Elsewhere on macOS, use
`/Applications/overdrive.app/Contents/MacOS/overdrive`. On Windows, read the
output through a pipe: the executable has no console of its own.

## Telling your agents

Agents do not know these commands by themselves. Add a line to the
`CLAUDE.md` or `AGENTS.md` of a project, or to a context profile:

```markdown
`$OVERDRIVE_CLI help` lists the commands to create worktrees, start tasks,
schedule them and change worktree hooks.
```

## Changes across projects

A change can span several projects, such as an API and a library it uses.
When an agent runs `task create` or `worktree create` for another project,
without `--branch` or `--existing-branch`, the new task works on the branch of
the agent's own task. The sidebar, by change, then shows both workspaces as
one change.

```sh
"$OVERDRIVE_CLI" task create --project my-library --prompt "Add a rate limiter" --wait
```

Agents learn this by themselves: the context of each task in a worktree lists
the other projects and this command. Turn it off with **Linked tasks across
projects** in the general settings.

## SSH connections

`overdrive ssh` lets the agent of a task use the SSH connections you saved,
once you allow it. See [SSH connections](ssh-connections.md); `overdrive mcp`
serves the same actions as MCP tools.

## Access

The application listens on the loopback interface only and writes the address
and a random token to `runtime/cli.json` in its configuration folder, readable
by you alone. Any process running as you can use it, agents included: they can
delete tasks, and set scripts that run when a worktree is created. Deleting a
task still refuses to lose work without `--force`. An agent whose sandbox
blocks the network cannot reach the application.
