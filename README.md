# gouvern-ai

A lightweight, local-first desktop cockpit for coding agents.

Run Claude Code, Codex, OpenCode or any CLI agent side by side, each in its own
git worktree and its own real terminal. Review the diff, stage and commit, give
each task a dedicated context, resume sessions after a restart and get notified
when an agent asks a question or finishes.

- **Native and light**: Go + Wails, one binary, no bundled Chromium.
- **Local-first**: no account, no relay, no telemetry.
- **Deep agent integration**: hooks for reliable status, exact session resume.
- **Specialised context**: reusable context profiles plus per-task notes,
  pinned files and issue description, injected into each agent.
- **Themes and plugins**: JSON themes and declarative plugins.

## Features

- **Worktrees**: each task gets its own branch and worktree, from the base
  branch, any revision, or an existing branch. Shared files such as `.env` are
  copied and a setup script runs first ([configuration](docs/configuration.md)).
- **Terminal first**: agents run their real interface in a pseudo-terminal,
  drawn with xterm.js, with split shells next to them and layouts kept per task.
- **Agents**: Claude Code, Codex and OpenCode built in, plus any command line
  agent declared in the settings or a plugin.
- **Review and commit**: the diff against the base branch, staging and
  discarding by file or hunk, commits and pushes.
- **Session resume**: each task resumes its last agent conversation, even
  after a restart.
- **Notifications**: native notifications when an agent asks a question,
  finishes its turn or fails.
- **Keyboard**: a command palette (`Cmd+K`) and shortcuts for tasks, panes and
  panels.
- **Themes and plugins**: light, dark, bundled and user themes, and
  declarative plugins ([themes and plugins](docs/plugins.md)).

## Development

Requirements: Go 1.26, Node 24, the Wails v3 CLI (`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`).

```sh
wails3 task dev    # run with hot reload
wails3 task test   # Go and frontend tests
wails3 task build  # production build in bin/
```

See [docs/conventions.md](docs/conventions.md) before contributing.

## License

MIT
