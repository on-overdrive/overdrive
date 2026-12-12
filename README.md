<h1 align="center">Overdrive 🚀</h1>

<p align="center">
  <strong>English</strong> ·
  <a href="README.fr.md">Français</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.zh.md">中文</a> ·
  <a href="README.ar.md">العربية</a>
</p>

<p align="center">
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-blue"></a>
  <a href="https://github.com/on-overdrive/overdrive/actions/workflows/continuous-integration.yml"><img alt="Continuous integration" src="https://github.com/on-overdrive/overdrive/actions/workflows/continuous-integration.yml/badge.svg?branch=main"></a>
  <img alt="macOS" src="https://img.shields.io/badge/macOS-supported-000000?logo=apple&logoColor=white">
  <img alt="Linux" src="https://img.shields.io/badge/Linux-supported-FCC624?logo=linux&logoColor=black">
  <img alt="Windows" src="https://img.shields.io/badge/Windows-supported-0078D4">
</p>

<p align="center">
  <img alt="An agent, a shell under it, and the source control panel with the checks of the branch" src="docs/assets/overdrive-2.png">
</p>

A lightweight, local-first desktop cockpit for coding agents.

Run Claude Code, Codex, OpenCode, Pi or any CLI agent side by side, each in its own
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
- **Agents**: Claude Code, Codex, OpenCode and Pi built in, plus any command line
  agent declared in the settings or a plugin.
- **Review and commit**: the diff against the base branch, staging and
  discarding by file or hunk, commits and pushes.
- **Pull request babysitting**: on GitHub, GitLab or Gitea, Overdrive checks the
  pull request of a task every few minutes, rebases it onto its base and pushes
  when that goes cleanly, and has the task's agent resolve conflicts, fix
  failing checks and answer review feedback, such as an automated review.
- **Agent transfer**: hand the work of a session over to another agent, with
  your notes and the previous conversation.
- **Session resume**: each task resumes its last agent conversation, even
  after a restart.
- **Command line**: agents create worktrees, start tasks, schedule them and
  change worktree hooks ([command line](docs/command-line.md)).
- **Run tab**: agents run the application where you see it too, and read its
  output while it keeps running ([command line](docs/command-line.md#running-the-application)).
- **SSH connections**: agents ask to run commands, copy files or forward ports
  on the hosts you saved, and wait until you allow it once, for the task or
  for the project ([SSH connections](docs/ssh-connections.md)).
- **Notifications**: native notifications when an agent asks a question,
  finishes its turn or fails.
- **Keyboard**: a command palette (`Cmd+K`) and shortcuts for tasks, panes and
  panels.
- **Themes and plugins**: light, dark, bundled and user themes, and
  declarative plugins ([themes and plugins](docs/plugins.md)).

<p align="center">
  <img alt="The pull request board: what to rework, what waits for review, what is approved and the drafts" src="docs/assets/overdrive-3.png">
</p>

## Install

macOS and Linux:

```sh
curl -fsSL https://raw.githubusercontent.com/on-overdrive/overdrive/main/install.sh | sh
```

Windows (PowerShell):

```powershell
irm https://raw.githubusercontent.com/on-overdrive/overdrive/main/install.ps1 | iex
```

Each [release](https://github.com/on-overdrive/overdrive/releases) also
ships a Windows installer, a macOS disk image and the archives the scripts
install. `install.sh --help` lists the options, such as `--version` and
`--uninstall`; `install.ps1` takes `-Version` and `-Uninstall`.

overdrive checks for updates every few hours and shows what a new version
brings. The update downloads in the background and applies on restart. On macOS,
terminals, agents and scripts keep running through it; on the other platforms,
the restart can wait for the running agent sessions and scripts to end. Linux needs GTK 4 and WebKitGTK 6.0, and every platform needs git.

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
