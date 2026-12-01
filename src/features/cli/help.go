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

  worktree create (--title T | --branch NAME | --existing-branch NAME)
                  [--project P] [--from REVISION]
  worktree list [--project P]
  worktree branches [--project P]

  schedule list
  schedule create --title T --prompt TEXT [--agent A] [--project P] [--profile ID]
                  (--at "2006-01-02 15:04" | --daily HH:MM | --weekly mon,thu --time HH:MM)
  schedule update SCHEDULE [the flags of create]
  schedule enable|disable|run|delete SCHEDULE

  worktree-hook show
  worktree-hook set [--project P | --global] <script | ->
  worktree-hook clear [--project P | --global]

TASK, P and SCHEDULE are identifiers, the start of one, or names. Inside a task,
TASK defaults to it (except for delete). P defaults to the project of the
current task or folder. A task or worktree created from a task in another
project, without --branch or --existing-branch, works on the branch of that
task, so Overdrive shows the change across both projects. A TEXT or script
given as "-" is read from the standard input. A worktree goes away with
"task delete".
`
