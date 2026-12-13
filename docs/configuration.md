# Project configuration

A repository can hold a `overdrive.yaml` file at its root to prepare the
worktree of every task. Commit it to share it with the team.

```yaml
worktree:
  # Where worktrees are created. Relative paths start at the repository.
  # Default: a "<repository>.worktrees" folder next to the repository.
  directory: ../my-project.worktrees
  # Untracked files copied from the repository into each new worktree.
  sharedFiles:
    - .env
    - config/local.json
  # Runs in a terminal of the task, before the agent starts.
  setupScript: npm install
```

When a task is deleted, the copied shared files do not count as uncommitted
changes. Any other change, and any commit missing from the base branch, makes
overdrive ask before deleting.

# How agents are followed

| Agent | Status | Session resume | Context |
| --- | --- | --- | --- |
| Claude Code | hooks given with `--settings` | identifier chosen with `--session-id`, resumed with `--resume` | appended with `--append-system-prompt` |
| Codex | `notify` program for finished turns, output for the rest | found in `~/.codex/sessions`, resumed with `codex resume` | first prompt pointing at the context file |
| OpenCode | generated plugin in `.opencode/plugin` | found with `opencode session list`, resumed with `--session` | first prompt pointing at the context file |
| Kimi Code | terminal output: bursts, silence, bell and notification sequences | found in `~/.kimi-code/session_index.jsonl`, resumed with `--session` | agent definition given with `--agent-file`, which keeps the default system prompt and points at the context file |
| Custom | terminal output: bursts, silence, bell and notification sequences | `resumeCommand` or `resumeLastCommand` | `{contextFile}` and `{prompt}` placeholders |

Kimi Code only takes hooks from the configuration of the user, which Overdrive
leaves alone, so its status is read from its terminal. It cannot start an
interactive session with a first instruction either: type it once the agent is
open. An agent you choose yourself in its extra flags, with `--agent` or
`--agent-file`, replaces the one carrying the context of the task.

Claude Code also runs `overdrive hook statusLine` as its status line. It
reports the context window of the task and the five hour and seven day limits
of the plan, shown in the status bar and the task header. When
`~/.claude/settings.json` declares a status line of your own, Overdrive runs
it and shows its output, so your status line stays as it was.

Hooks call `overdrive hook <event>`, which reports to the running application
over the loopback interface with a token only the agents it started know.

The context of a task is written to `.overdrive/context.md` in its worktree,
excluded from git through `.git/info/exclude`. It combines the context
profile, the issue, the notes and the pinned files, and is written again each
time the agent starts or resumes.
