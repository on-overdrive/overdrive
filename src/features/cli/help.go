package cli

const usageText = `Drive the running Overdrive application. Results are JSON.

Usage: overdrive <command> <action> [arguments]

  project list
  project add <folder>
  agent list

  task list [--project P]
  task show [TASK]
  task create --title T [--agent A] [--prompt TEXT] [--project P] [--branch NAME]
              [--from REVISION | --existing-branch NAME] [--profile ID]
              [--notes TEXT] [--no-agent] [--wait]
  task start [TASK] [--agent A] [--prompt TEXT]
  task resume [TASK]
  task stop [TASK]
  task rename TASK TITLE
  task delete TASK [--delete-branch] [--force]

  app run [--save] [-- COMMAND]
  app logs [--lines 200]
  app stop

  worktree create (--title T | --branch NAME | --existing-branch NAME)
                  [--project P] [--from REVISION]
  worktree list [--project P]
  worktree branches [--project P]

  schedule list
  schedule create --title T --prompt TEXT [--agent A] [--project P | --bot NAME] [--profile ID]
                  (--at "2006-01-02 15:04" | --daily HH:MM | --weekly mon,thu --time HH:MM)
  schedule update SCHEDULE [the flags of create]
  schedule enable|disable|run|delete SCHEDULE

  worktree-hook show
  worktree-hook set [--project P | --global] <script | ->
  worktree-hook clear [--project P | --global]

  ssh list
  ssh run CONNECTION [--reason TEXT] [--timeout 5m] -- COMMAND
  ssh upload CONNECTION LOCAL REMOTE [--reason TEXT]
  ssh download CONNECTION REMOTE LOCAL [--reason TEXT]
  ssh forward CONNECTION --remote-port PORT [--remote-host HOST] [--reason TEXT]
  ssh tunnels
  ssh close-tunnel TUNNEL

  bot list
  bot send --bot NAME --message TEXT
  bot tell --message TEXT
  bot react --on overdrive-started|computer-woke (--prompt TEXT | --off) [--bot NAME]

  mcp    serves the ssh actions as MCP tools on the standard streams

TASK, P and SCHEDULE are identifiers, the start of one, or names. Inside a task,
TASK defaults to it (except for delete). P defaults to the project of the
current task or folder. A task or worktree created from a task in another
project, without --branch or --existing-branch, works on the branch of that
task, so Overdrive shows the change across both projects. A TEXT or script
given as "-" is read from the standard input. A worktree goes away with
"task delete".

The app commands run the project of the current task in the Run tab of its
workspace, where the user sees it too. "app run" returns at once and replaces
the previous run; without COMMAND it runs the one the user set for the project,
or else one guessed from its files. COMMAND runs in the current folder.
What runs becomes the run command of the project, unless the user set one;
--save replaces that one too. "app logs" prints the latest lines and whether it still runs, without waiting.

A schedule with --bot wakes that bot: its prompt opens a new conversation with
it. "bot send" opens a conversation with a bot, starting from the message.
"bot tell" lets a bot show the user a message, with a notification.
"bot react" makes a bot, by default the one running the command, open a
conversation with the prompt when Overdrive opens or the computer wakes.

The ssh commands work from the agent of a task only. Each asks the user, who
may allow the connection once, for the task or for the project; the command
waits for the answer. Local paths stay inside the worktree of the task.
`
