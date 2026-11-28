# overdrive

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

## Install

macOS and Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/on-overdrive/overdrive-app/main/install.sh | sh
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/on-overdrive/overdrive-app/main/install.ps1 | iex
```

Each [release](https://github.com/on-overdrive/overdrive-app/releases) also
ships a Windows installer, a macOS disk image and the archives the scripts
install. `install.sh --help` lists the options, such as `--version` and
`--uninstall`; `install.ps1` takes `-Version` and `-Uninstall`.

overdrive checks for updates every few hours and shows what a new version
brings. The update downloads in the background and applies on restart, which
waits for the running agent sessions and scripts to end. Linux needs GTK 4 and
WebKitGTK 6.0, and every platform needs git.

## Development

Requirements: Go 1.26, Node 24, the Wails v3 CLI (`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`).

```sh
wails3 task dev    # run with hot reload
wails3 task test   # Go and frontend tests
wails3 task build  # production build in bin/
```

To publish a version, describe it under `Unreleased` in `CHANGELOG.md`, then
run `wails3 task release VERSION=x.y.z`: the tag builds the installers and the
archives and publishes the release, with that section as its notes.

See [docs/conventions.md](docs/conventions.md) before contributing.

## License

MIT
