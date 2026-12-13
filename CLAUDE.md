# overdrive

Local-first desktop cockpit for coding agents (Claude Code, Codex, OpenCode, Pi,
Kimi Code and custom CLIs). Each task runs an agent in a real terminal inside
its own git worktree. Stack: Go + Wails v3, Angular 22 (zoneless, standalone,
signals).

Read `docs/conventions.md` before changing code. The essentials:

- Vertical feature slices in `src/features/<name>`; features never import each
  other, they declare interfaces wired in `src/app`.
- Full words only, no abbreviations (see the allowed initialisms).
- Small Angular components; state lives in signal stores.
- Generated bindings in `frontend/bindings` are committed; regenerate them with
  `wails3 task bindings` after changing a bound Go method.

Commands:

- `wails3 task dev` runs the application with hot reload.
- `wails3 task test` runs Go and frontend tests.
- `wails3 task lint` runs golangci-lint and Prettier.
