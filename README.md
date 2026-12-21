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
  <a href="https://on-overdrive.github.io/#film"><img alt="The Overdrive window: the projects and their tasks, a conversation with an agent, and the pull request with its checks" src="docs/assets/overdrive-4.png"></a>
</p>

<p align="center">
  <a href="https://on-overdrive.github.io/#film">Watch the 45-second tour with sound</a> ·
  <a href="#install">Install</a> ·
  <a href="https://on-overdrive.github.io/">Website</a>
</p>

Overdrive is a desktop app that runs Claude Code, Codex, OpenCode, Pi,
Kimi Code or any command line agent side by side, each in its own git worktree
and its own real terminal. You review the diff, and decide what ships.

- **Light**: a 9 MB download. Go + Wails, one binary, no bundled Chromium.
- **Local-first**: no account, no relay, no telemetry.
- **Open source**: MIT license, on macOS, Linux and Windows.

## Highlights

### Every task gets its own worktree

Paste a Jira or Linear link and the task fills itself in. Overdrive creates the
branch and its worktree, copies shared files such as `.env`, runs your setup
script and starts the agent in a real terminal
([configuration](docs/configuration.md)).

<img alt="A branch leaves main, then Claude Code edits files and runs the tests in its terminal" src="docs/assets/work.gif" width="760">

### Review the diff, and send your comments back

Comment on the lines you would change: the agent gets every comment at once and
fixes them. Then stage or discard by file or hunk, commit and push.

<img alt="A comment is left on a line of the diff, and the agent adds the missing line" src="docs/assets/review.gif" width="760">

### Pull requests that look after themselves

Turn on babysitting, on GitHub, GitLab or Gitea. Overdrive checks the pull
request every few minutes, rebases it onto its base and pushes when that goes
cleanly, and has the agent resolve conflicts, fix failing checks and answer
review feedback.

<img alt="A failing check is sent to the agent, and all six checks pass" src="docs/assets/checks.gif" width="520">

### Out of tokens? Hand it to another agent

See when you will reach the limits of your Claude plan at the current pace, and
transfer the session to another agent, in the same worktree or another one, with
your notes and the previous conversation.

<img alt="The usage of a Claude plan climbs to 62%, and its projection reaches the limit" src="docs/assets/usage.gif" width="600">

## More features

- **Agents**: Claude Code, Codex, OpenCode, Pi and Kimi Code built in, plus any
  command line agent declared in the settings or a plugin. Hooks
  report a reliable status for the agents that have them.
- **Session resume**: each task resumes its last agent conversation, even
  after a restart.
- **Context**: reusable context profiles plus per-task notes, pinned files and
  issue description, injected into each agent.
- **Split shells**: open shells next to the agent, with a layout kept per task.
- **Run tab**: agents run the application where you see it too, and read its
  output while it keeps running ([command line](docs/command-line.md#running-the-application)).
- **Command line**: agents create worktrees, start tasks, schedule them and
  change worktree hooks ([command line](docs/command-line.md)).
- **SSH connections**: agents ask to run commands, copy files or forward ports
  on the hosts you saved, and wait until you allow it once, for the task or
  for the project ([SSH connections](docs/ssh-connections.md)).
- **Notifications**: native notifications when an agent asks a question,
  finishes its turn or fails.
- **Keyboard**: a command palette (`Cmd+K`) and shortcuts for tasks, panes and
  panels.
- **Themes and plugins**: light, dark, bundled and user themes, and plugins
  limited to the permissions you allow ([themes and plugins](docs/plugins.md)).

<p align="center">
  <img alt="An agent, a shell under it, and the source control panel with the checks of the branch" src="docs/assets/overdrive-2.png">
</p>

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

Development versions come from the `develop` branch: run
`wails3 task release VERSION=x.y.z-dev` there, then `x.y.z-dev2` and so on for
the next ones of the same version. The tag publishes a prerelease,
offered only to those who chose the Dev channel in the settings, and the changes
stay under `Unreleased` for the stable version.

See [docs/conventions.md](docs/conventions.md) before contributing.

## License

MIT
