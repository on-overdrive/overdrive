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
              [--notes TEXT] [--model M] [--effort E] [--no-agent] [--wait]
  task start [TASK] [--agent A] [--prompt TEXT] [--model M] [--effort E]
  task resume [TASK] [--prompt TEXT]
  task stop [TASK] [--terminal ID]
  task agents [TASK]
  task read [TASK] [--terminal ID] [--messages 10] [--screen]
  task wait TASK [--terminal ID] [--timeout 90s]
  task send TASK --message TEXT [--now] [--terminal ID]
  task interrupt TASK [--terminal ID]
  task rename TASK TITLE
  task delete TASK [--delete-branch] [--force]

  team show [TASK]
  team signal NAME [--message TEXT] [--failed]
  team wait NAME [--next] [--timeout 90s]

  stage show [TASK]
  stage finish STAGE [--next STAGE] [--report TEXT]
  stage move [TASK] --to STAGE [--report TEXT]

  app run [--save] [--outside-sandbox [--reason TEXT]] [-- COMMAND]
  app logs [--lines 200]
  app stop

  worktree create (--title T | --branch NAME | --existing-branch NAME)
                  [--project P] [--from REVISION]
  worktree list [--project P]
  worktree branches [--project P]
  worktree status [TASK]
  worktree restore [TASK]
  worktree delete TASK [--delete-branch] [--force]

  schedule list
  schedule create --title T --prompt TEXT [--agent A] [--project P | --bot NAME] [--profile ID]
                  (--at "2006-01-02 15:04" | --daily HH:MM | --weekly mon,thu --time HH:MM)
  schedule update SCHEDULE [the flags of create]
  schedule enable|disable|run|delete SCHEDULE

  worktree-hook show
  worktree-hook set [--project P | --global] <script | ->
  worktree-hook clear [--project P | --global]

  sandbox run [--reason TEXT] [--timeout 5m] -- COMMAND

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

  review board
  review show [TASK]

  mcp    serves pull requests, tasks, app and ssh actions as MCP tools on the
         standard streams

TASK, P and SCHEDULE are identifiers, the start of one, or names. Inside a task,
TASK defaults to it (except for delete). P defaults to the project of the
current task or folder. A task or worktree created from a task in another
project, without --branch or --existing-branch, works on the branch of that
task, so Overdrive shows the change across both projects. A TEXT or script
given as "-" is read from the standard input. "worktree delete" is "task
delete": a worktree and its task go away together. "worktree status" tells what
that would lose.

"task agents" lists the agents of a task or, without TASK, those that run in
every task. The commands about one agent take the only one that runs, else the
first of the task; --terminal names another, by its terminalId. An agent that
writes to its own task means the other one that runs there. "task read"
gives its latest messages, with the end of its terminal when it asks for
something. "task wait" returns once it ends its turn, asks the user for
something or stops; timedOut tells that it still works. "task send" writes to
it, signed as you; --now makes Claude Code read it before its turn ends. It is
refused while a permission or a question may be open: only the user answers
those. "task interrupt" stops its turn.

A task an agent creates, in any project, joins its team: that agent leads it,
and Overdrive writes to it each time the agent of a member ends its turn. Bots
lead no team. "team signal" tells the team that something is ready, such as a
generated client, or failed. "team wait" returns the signal when it was already
raised; else Overdrive writes to the agent once it is, so it can end its turn.
--next ignores a signal raised before. --timeout blocks instead, for an agent
Overdrive does not write to, which willBeTold tells.

The stage commands follow the workflow of the user, whose stages are for an
agent or for the user. "stage show" tells the stage of a task, what to do there
and the stages that may follow. "stage finish" tells that the work of a stage of
the current task is done, and moves it on; --next is needed when several stages
may follow, and --report tells whoever works there what was done, found and left:
a stage that starts another conversation needs one. Its result holds the
instruction of the new stage, or tells that the checks of the project run first:
the agent then ends its turn, and is told what failed. A stage that ends the
tasks once their pull request is merged takes no other from an agent: the task
stays, for the user to merge. "stage move" puts
a task in another stage and gives the instruction to its agent. An agent follows
the links between the stages, and does not end those of the user, but takes its
task back from them when the user asks for changes. Run by no agent, "stage
move" waits for the user to agree in the window of Overdrive.

The app commands run the project of the current task in the Run tab of its
workspace, where the user sees it too. "app run" returns at once and replaces
the previous run; without COMMAND it runs the one the user set for the project,
or else one guessed from its files. COMMAND runs in the current folder.
What runs becomes the run command of the project, unless the user set one;
--save replaces that one too. Started by an agent in a sandbox, it runs in one
too: on macOS it reaches local ports only, and never Docker. --outside-sandbox
asks the user to let it run outside, as "sandbox run" does. "app logs" prints the latest lines and whether it still runs, without waiting.

A schedule with --bot wakes that bot: each run continues the conversation of
the previous one, or opens one the first time. "bot send" opens a conversation with a bot, starting from the message.
"bot tell" lets a bot show the user a message, with a notification.
"bot react" makes a bot, by default the one running the command, work
from the prompt when Overdrive opens or the computer wakes, in the same way.

"sandbox run" runs a command outside the sandbox of the agent of a task. It asks
the user, who may allow this exact command once, until the agent stops, or for the
project, and waits for the answer.

Overdrive runs outside any sandbox. So when an agent in one, or a command that
names no agent, asks it to run or keep something freer, such as a worktree hook,
a schedule, a new project or an agent without a sandbox, the command waits for
the user to answer in the window. No answer within 10 minutes counts as no.

The ssh commands work from the agent of a task only. Each asks the user, who
may allow the connection once, for the task or for the project; the command
waits for the answer. Local paths stay inside the worktree of the task.
`
