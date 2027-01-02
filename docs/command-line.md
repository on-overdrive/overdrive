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
projects** in the general settings. From the main workspace of a project, the
new task gets a branch of its own instead; `--branch` gives several tasks the
same one.

## Teams: a lead and its tasks

The agent that starts tasks leads them, from a worktree or the main workspace of
a project, in its project or in others. Say a ticket opened in project A also
changes B and C: describe the whole change to an agent of A. It starts a task in B and one in C, gives each its part, and
follows them to the end. A task started by a member joins the same team, so a
team has one lead.

- Each time the agent of a member ends its turn or stops on an error, Overdrive
  writes its last message to the lead, which needs no polling.
- The agents wait for each other with signals. When the build of B has
  generated the client that C needs:

```sh
"$OVERDRIVE_CLI" team signal client-generated --message "api-client 2.4.0-SNAPSHOT, in ../b/client"
"$OVERDRIVE_CLI" team signal client-generated --failed --message "The build breaks on OrderResource"
"$OVERDRIVE_CLI" team wait client-generated
"$OVERDRIVE_CLI" team show
```

`team wait` returns at once. When the signal is not there yet, the agent ends
its turn and Overdrive writes to it once the signal is raised, so waiting costs
no token. `--next` ignores a signal raised before. `team show` lists the
members, their worktrees, who waits for what and the signals.

The messages are kept until the agent can take them: while it asks you for
something, while it does not run, or while automatic work is paused by the token
savings. Overdrive never starts an agent you stopped again. It does not write
to Kimi Code and custom agents: they wait with `team wait NAME --timeout 90s`,
and as leads they follow their members with `task wait`.

The sidebar and the header of the agent show who leads and who is led; a click
goes from one to the other. With several agents in a workspace, the one that
started the tasks leads them, and gets the messages. Signals are shared by the
tasks started from one workspace: give those of each change their own names.

Bots lead no team, and neither does a task created with `--no-agent` join one.
Deleting the lead leaves its members as tasks of their own.

## Stages

The stages are those of the factory, an experiment to turn on in the settings,
under General. While it is off, agents hear nothing of them.

Each agent is told the stage of its task in the workflow of the factory, the
instruction of that stage and the stages that may follow. It moves the task on
itself once the work of the stage is done:

```sh
"$OVERDRIVE_CLI" stage show
"$OVERDRIVE_CLI" stage finish "Implementation" --report "Added the cart; no test covers discounts"
"$OVERDRIVE_CLI" stage finish "Review" --next "Implementation"
"$OVERDRIVE_CLI" stage move login --to "Review"
```

`--report` tells whoever works in the next stage what was done, found and left.
It is needed when that stage goes on in another conversation. When the stage
asks for checks, `stage finish` answers at once that they run: the agent ends its
turn, the task moves on once they pass, and the agent is told what fails.

`stage finish` answers with the new stage and its instruction, which the agent
goes on with in the same turn. An agent only follows the links of the workflow,
and does not end a stage that is for you. When you ask for changes, in the
factory or in its chat, it takes the task back to its stage with
`stage move --to "Implementation"`, then finishes that stage again. A task also
moves when its pull request opens or is merged, to the stage that takes those;
its agent then gets the instruction of that stage, unless it is stopped.

A `stage move` that no known agent runs, such as one you type in your terminal,
may put a task in any stage, as you do in the factory. So Overdrive asks you first
in its window, each time, with the task and the stage. No answer within 10 minutes
counts as no. An agent that hides who it is gets the same question; one that does
not follows the rules above, and so do the bots.

## Agents that share a folder

Two agents can work in the same workspace, each in its tab: they share its
folder, its branch and its uncommitted changes. When both are at work,
Overdrive tells each one what you asked the other, how to read what it did and
how to write to it. It also asks them to commit their own files only, to never
undo the changes of the other, and to warn it before they change the same file.

```sh
"$OVERDRIVE_CLI" task send main --message "I renamed UpdateStore.check, pull it in"
"$OVERDRIVE_CLI" task read main --terminal TERMINAL
```

`task send` to their own task reaches the other agent that runs there; with more
than two, `--terminal` names one. The header of each agent shows who it is in
sync with, and the chat shows every message they get. An agent hears about the
other again when you ask that one something new, and is never woken for it.

Overdrive cannot write to Kimi Code and custom agents: the header then only
tells that the folder is shared. An agent you start by hand in a shell is not
told either.

## Following and guiding agents

A bot, or an agent you put in charge, can look after the agents of other
tasks:

```sh
"$OVERDRIVE_CLI" task agents
"$OVERDRIVE_CLI" task read "Fix the login"
"$OVERDRIVE_CLI" task wait "Fix the login" --timeout 10m
"$OVERDRIVE_CLI" task send "Fix the login" --message "Keep the old route too"
"$OVERDRIVE_CLI" task interrupt "Fix the login"
"$OVERDRIVE_CLI" task resume "Fix the login" --prompt "Now write the tests"
"$OVERDRIVE_CLI" worktree status "Fix the login"
```

`task agents` lists the running agents of every task with their status, and
`task read` the latest messages of one. `task wait` returns when an agent ends
its turn, asks you for something or stops. `worktree status` tells what
deleting a worktree would lose. `task create` and `task start` take `--model`
and `--effort` for a new agent, and so does the `task_create` tool of the
agents; a resumed agent goes on with the model of its conversation.

`task send` types the message into the agent, which learns who sent it and that
it is not you. Overdrive refuses when a permission or a question may be open
in the terminal, so no agent grants one in your place:

- Claude Code, OpenCode and Pi take messages at any other time, also at work;
- Codex does not report its permission requests, so it takes none while a
  command is unfinished;
- Kimi Code and custom agents report nothing, so nothing is sent to them.

The bots learn these commands by themselves, in their next conversation.

## Running the application

When you ask an agent to run the application, it starts it through Overdrive,
in the Run tab of its workspace, so you see it too:

```sh
"$OVERDRIVE_CLI" app run
"$OVERDRIVE_CLI" app run -- npm run dev
"$OVERDRIVE_CLI" app run --save -- npm run dev
"$OVERDRIVE_CLI" app logs --lines 500
"$OVERDRIVE_CLI" app stop
```

`app run` returns at once and replaces the previous run of the workspace,
yours included. Without a command it uses the run command of the project, or
else one guessed from its files. `app logs` prints the latest lines and whether
the application still runs, without waiting; it reads a run you started too.
The tab opens behind the one on screen. Agents learn this by themselves, from
the context of their task, when their session starts.

The command also becomes the run command of the project, the one of the Run
button, in every workspace. One started in a subfolder is saved with the `cd`
it needs; one that names the folder of its worktree is not saved. Agents can
change a run command they configured, but leave the one you saved yourself
alone, unless you ask them to change it: `--save` does that.

Started by an agent in a sandbox, the application runs in one too, without a
question: it writes only to the worktree, its git repository, the package caches
and a temporary folder, and reads no credentials. What that breaks:

- On macOS it reaches local ports only. What needs the network, such as a remote
  database or `npm install`, fails.
- On Linux it reaches the network: cut from it, your browser could not open the
  application either. On Windows neither the network nor what it reads is limited.
- Docker is out of reach on macOS and Linux.
- On macOS and Linux it opens no window on your desktop.

On Linux, sharing your network leaves this open:

- It reaches what listens on your computer, such as a database on a local port,
  or Docker if you set it to listen on one.
- Some programs, such as the X server that shows your windows, also listen on a
  socket without a file (an “abstract” one), which only Linux 6.12 or later, with
  Landlock on, lets Overdrive close. Before it, an application started by an agent
  can reach your X server and, where the server lets in every program of yours, as
  many do, type in your other windows and so leave the sandbox. Overdrive hides
  the key of the X server, `~/.Xauthority` or the file `XAUTHORITY` names, which
  is enough only where the server asks for it. With an older system, prefer a
  Wayland session, where mostly the applications that still use X11 are exposed.
- The sandbox hides the sockets in `/run` and `/tmp` and that of Docker Desktop,
  not one a program keeps elsewhere, such as in your home folder.

The agent is told so, and can ask you to let the application run outside with
`app run --outside-sandbox --reason TEXT`. You answer as for
[any other command](#leaving-the-sandbox). One you always allow for the project
then runs outside without the option.

The Run button still runs outside a sandbox, with all your rights. So it first
shows you a run command that an agent in a sandbox wrote, and runs it once you
saved it.

## SSH connections

`overdrive ssh` lets the agent of a task use the SSH connections you saved,
once you allow it. See [SSH connections](ssh-connections.md).

## Leaving the sandbox

An agent whose sandbox blocks a command can ask you to run it outside, with
`overdrive sandbox run --reason TEXT -- COMMAND` or the `sandbox_run` tool. The
request shows in its chat, in the factory, or over the window elsewhere, and
Overdrive runs nothing until you answer, whatever the permission mode of the
agent:

- **Deny** tells the agent, which looks for another way.
- **Allow once** runs the command this time.
- **Allow for this session** also allows it until the agent stops.
- **Always for this project** also allows it for every agent of the project,
  until you revoke it in the settings of the agent, under Sandbox. Given for the
  command of the [checks](workflows.md#before-a-task-moves-on) at the root of the
  worktree, it lets the checks run outside the sandbox too.

The last two allow this exact command in this folder: `docker compose up` does
not allow `docker compose down`. An agent can still change a script such a
command starts, like `./deploy.sh`. The command runs with all your rights, for
2 minutes unless the agent asks for more, up to 30. A request left without an
answer for 10 minutes counts as denied. On Windows, where the sandbox holds the
whole agent, agents cannot leave it yet.

## What Overdrive runs for an agent in the sandbox

Overdrive itself runs outside any sandbox. An agent in one could have it run
something in its place, so these commands show you exactly what would run or be
kept, and wait for your answer in the window:

- `worktree-hook set`, for a project or for all of them;
- `schedule create`, `update`, `enable` and `run`;
- `project add`;
- `task create` and `worktree create` when the project has a setup script, which
  may start a file the agent wrote. Nothing else runs if the script changes after
  you read it. You can allow it from now on;
- `task create`, `task start` and `task resume` when the agent would run without a
  sandbox, and `bot send` and `bot react` for a bot that has none.

Nobody can tell a command you type in your own terminal from one of an agent that
hides who it is. So, from the day an agent ran in a sandbox on this computer, the
same commands ask you too when you type them yourself. An agent without a sandbox
is asked nothing: it can already run anything as you.

Some ways are not closed:

- An agent can still change a file that a command you allowed or saved starts,
  such as `./start.sh` or a script of `package.json`. Use what an agent wrote with
  the same care as its code.
- `task send` and `bot tell` may write to a running agent that has no sandbox. The
  message says it does not come from you, but that agent decides what to do of it.
- Overdrive knows its own sandbox only, not the one of Codex: such an agent counts
  as one without a sandbox.

## Links and the sandbox of an agent

An agent in the sandbox may write to the package caches, such as `~/.npm` or
`~/go/pkg/mod`. On macOS it can put a link in place of most of them, which would
open what the link leads to, such as your home folder, to the next agent. Nobody
can tell such a link from one you made, so a link opens nothing:

- A cache that is a link stays read only, also when you moved it to another disk
  on purpose. The agent is told which ones, and what you can do. To open it on
  macOS and Linux, name the folder the link leads to in your own settings of
  Claude Code, `~/.claude/settings.json`, which an agent in the sandbox cannot
  change, then restart the agent:

  ```json
  { "sandbox": { "filesystem": { "allowWrite": ["/Volumes/Disk/npm"] } } }
  ```

  A cache reached through a link, such as `~/go/pkg/mod` when `~/go` is one,
  needs the same: Claude Code leaves it read only too. On Windows, put the folder
  back in place of the link, or run the agent without its sandbox.
- No agent starts in a worktree that has become a link, or is reached through one,
  where an agent in the sandbox could have put it. The message names it. A project
  you moved yourself, leaving a link in its place, still works on macOS and Linux.
- On Windows, an agent in the sandbox does not start either when its worktree, the
  git folder of its repository, the folder of Claude Code or its `.claude.json` is
  a link, whoever made it. Open the project where it really is. For the folder of
  Claude Code, set `CLAUDE_CONFIG_DIR` to the real one, with `.claude.json` in it.

Some ways are not closed:

- A link an agent left in place of a cache stays there, and what you run outside
  the sandbox, such as `npm`, follows it. Remove one you did not make.
- On Windows, a program that puts a link in place of a folder at the very moment
  the sandbox opens it can still open another one. What an earlier version of
  Overdrive opened through a link stays open to the agents. An agent without a
  sandbox of Overdrive, such as Codex, starts where a worktree that became a link
  leads.
- On macOS and Linux, an agent in the sandbox can still replace a worktree kept
  inside the folder it works in, such as the main checkout, in the instant between
  the moment Overdrive looks at it and the one an agent starts there.
- Overdrive hands the folders to Claude Code, whose sandbox decides what to open
  on macOS and Linux. Keeping an agent from replacing its own worktree, or the git
  folder, is up to it.

## Reading a repository an agent in the sandbox could write

Git runs programs a repository sets up, such as hooks, filters, diff and merge
drivers and file monitors. An agent in the sandbox can write such a program, or
add a nested repository that names one, and Overdrive runs git outside the
sandbox. So once an agent ran in the sandbox in a project, and from then on,
Overdrive reads its worktrees and its main checkout without running any program:

- The reads use a configuration of their own, with only the settings that name
  no program, such as the ignored files or the line endings.
- The edits inside submodules are not shown, only that a submodule is at another
  commit. The changes say so.
- Files that go through a filter, such as those of Git LFS or git-crypt, are
  compared as they are on the disk, so they may show as modified.
- An object missing from a partial clone is not fetched.

This covers the changes, the history, the branches, the search and what deleting
a worktree would lose.

## Changing a repository an agent in the sandbox could write

In the same projects, what Overdrive changes runs in the sandbox of the agents,
with the hooks, the filters and the merge drivers of the repository: staging,
discarding, commits, merges, rebases, reverts and changes of branch. There, a
hook writes only to the worktree, its git repository, the package caches and a
temporary folder. It reads no credentials and reaches local ports only; on
Windows, neither what it reads nor the network is limited. When the sandbox
cannot start, nothing runs and Overdrive says why.

- When a hook stops a commit, a push, a merge, a rebase or a pull, or the change
  of a branch on its remote, Overdrive shows what it said and offers to go on
  without the hooks. It never skips them by itself. Giving up leaves the branch
  as it was, but what a pull fetched stays. Without the hooks, git still runs in
  the sandbox.
- Git follows the links it finds in a git folder, and an agent can leave some
  there. So everything that writes to the repository does it in the sandbox,
  branches and tags included, where a link leads nowhere else. Nothing runs when
  the worktree or the git folder has itself become a link, and the message names
  it. A project you moved yourself, leaving a link in its place, still works as
  long as no agent in the sandbox can write where that link is.
- What Overdrive writes itself for an agent, such as the context of its task or a
  plugin, goes through no link either. When `.overdrive` or `.opencode` is one in
  the worktree, the agent does not start and the message names it.
- The temporary folder of these commands is one of Overdrive, where no agent in
  the sandbox writes, the same as for the checks. A package cache that is a link,
  such as an `~/.npm` moved to another disk, stays read only for the hooks.
- Your commits are signed once the sandbox ended, with the program of your own
  configuration of git. A commit that cannot be signed is undone. Only the
  commits you asked for are signed: when a hook or an agent added others, none
  is, all stay and Overdrive says so. A hook still can change the files of a
  commit before you sign it, as hooks that format code do.
- Fetches, pushes and signatures need your credentials or your keys, so they run
  outside the sandbox, without any hook and with your own configuration, in a
  copy of what names the commits. What they bring then enters the repository from
  inside the sandbox. The `pre-push` hook runs in the sandbox before. A pull is a
  fetch, then a merge or a rebase.
- A setting of the repository that tells how to reach a remote is refused when it
  could run a program or send a password elsewhere, such as `http.proxy` or a
  `core.sshCommand` that does more than choose a key. Set it in your own
  configuration, with `git config --global`. A remote in a folder the agents may
  write is refused too.
- The babysitter skips the hooks. So do the worktrees of the tasks when they are
  added or removed: a `post-checkout` hook does not run there. Use the scripts of
  the project to prepare a new worktree.
- A merge, a rebase, a pull, a cherry-pick, a revert or a change of branch that
  would change what the sandbox protects, such as `.claude/settings.json` or
  `.mcp.json`, is refused before it starts: do it in a terminal. On Windows the
  sandbox does not protect these files, and nothing is refused.
- Git LFS downloads nothing in the sandbox: a file it lacks stays a pointer until
  you run `git lfs pull`. Pushing without the hooks does not send its files.

Some ways are not closed:

- On Windows, the programs a read could run are turned off by name rather than
  left out, so one an agent adds at that very moment could still run. Creating,
  renaming and deleting a branch also happen outside the sandbox there, and
  follow a folder an agent linked elsewhere.
- On Linux and Windows, a program that puts a link in place of a folder at the
  very moment the sandbox opens it can still open another one, as for
  [the checks of a stage](workflows.md#before-a-task-moves-on). It needs a folder
  where an agent in the sandbox writes: a worktree kept beside the repository is
  in none.
- A worktree kept inside a folder an agent in the sandbox works in, such as the
  main checkout, is reached through folders that agent can replace by links. One
  that leads to another repository with a folder of the same name opens it.
- Saving a file from the editor or the review, and a download over SSH, look for
  links that leave the worktree, then write: one put in between is followed.
- Cloning a project into a folder where an agent in the sandbox works writes
  there outside the sandbox.

## Pull requests

`overdrive review board` lists your open pull requests on the connected forges,
the ones you wrote and the ones you are asked to review. `overdrive review show
[TASK]` tells where the branch of a task stands: its pull request and its
builds.

## MCP

Claude Code, Codex and OpenCode start with the `overdrive` MCP server,
`overdrive mcp`, which serves these commands as tools: `pull_requests_list`,
`pull_request_status`, `project_list`, `task_list`, `task_show`,
`task_create`, `task_read`, `task_send`, `team_show`, `team_signal`,
`team_wait`, `stage_show`, `stage_finish`, `stage_move`, `app_run`, `app_logs`,
`app_stop`, `sandbox_run` for agents in a sandbox,
and the `ssh_` tools. Agents started earlier get them when they start again.
Settings > Token savings turns each tool off, or all of them at once.

## Access

The application listens on the loopback interface only and writes the address
and a random token to `runtime/cli.json` in its configuration folder, readable
by you alone. An agent can read that file, so it only tells that a program of
yours calls, not that you do. An agent whose sandbox blocks the network cannot
reach the application.

Each agent also gets a secret token when it starts, in its environment, as
`OVERDRIVE_AGENT_PROOF`. Overdrive tells from it which agent calls, its task and
whether it works in a sandbox, whatever the command says. It is another one at
each start, works until the agent stops, and goes on working when Overdrive
restarts or updates. Overdrive keeps only a digest of it, and puts it on no
command line and in no file.

A command without a token of a running agent belongs to no task, and uses nothing
you allowed to an agent: neither a command outside the sandbox nor an SSH
connection. It is you in a terminal, or an agent that hides; Overdrive cannot
tell, so it [asks in its window](#what-overdrive-runs-for-an-agent-in-the-sandbox).
After a few seconds the command reminds you to look there.

An agent still running since before the update that brought these tokens keeps its
task, but what it says is not proven: until you start it again, it is asked like
an agent in a sandbox and cannot use what you allowed. This matters only if an
agent ever ran in a sandbox on this computer.

What this protects, and what it does not:

- On macOS and Linux, a command in the sandbox of an agent cannot read the
  environment of the other agents. Their tokens are out of its reach.
- An agent without a sandbox runs as you: it can read them, like anything of
  yours. On Windows, the sandbox may not hide the other programs either. There the
  tokens avoid mistakes; they do not stop an agent that means to cheat.
- An agent that prints its whole environment writes its token in its conversation,
  which the other agents can read. It works until that agent stops.
- Any program of yours, and so any agent, can still read the conversations of your
  agents, write to them, stop them and delete tasks, without a question. Deleting a
  task refuses to lose work without `--force`, which an agent can give.
- The hooks by which agents report their status use a token they all share: an
  agent can report a false status for another.
