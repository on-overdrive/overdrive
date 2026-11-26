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
