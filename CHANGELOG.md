# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- The pull request board reads GitHub too, from a saved token or the login
  of the GitHub CLI, next to Gitea: each card shows its forge, and a filter
  keeps one forge when both are connected. The checks of each pull request
  name the failing ones and open their page, and a notification tells when
  the checks of your pull requests fail or pass again.

## [0.0.1] - 2026-11-28

### Added

- Tasks that run Claude Code, Codex, OpenCode or any command line agent in
  its own git worktree and real terminal, with split panes and tabs to drag
  around.
- Review and commit from the side panel: the diff against the base branch,
  staging by file or hunk, the commit graph, pull, push and periodic fetches.
- Pull requests and builds of each branch, from GitHub, Gitea and Jenkins, and
  tasks started from a Jira issue, given in its own optional field.
- A Gitea pull request board: the pull requests you wrote and the ones you
  review, sorted by what they need, with their reviewers, checks, conflicts,
  latest feedback and a mark when Claude reviewed them. Open a branch or
  start a Claude review from a card.
- Background checks of the pull requests at a chosen interval, with desktop
  notifications for new review requests, new feedback, commits after your
  review, failing checks and conflicts. The board can be turned off.
- A flame on each project while a Claude Code prompt cache is still warm,
  with the minutes left before it goes cold.
- The default agent of new tasks, chosen in the settings.
- Context profiles, worktree hooks, scripts, "Open in" for the installed
  editors and a forecast of the Claude plan limits.
- Light and dark themes, plugins, and an interface in English, French,
  Spanish, Chinese and Arabic.
- Installers for macOS, Linux and Windows, and updates from within the
  application that never interrupt a running session.

[Unreleased]: https://github.com/on-overdrive/overdrive-app/compare/v0.0.1...HEAD
[0.0.1]: https://github.com/on-overdrive/overdrive-app/releases/tag/v0.0.1
