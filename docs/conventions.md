# Conventions

This document is the reference for anyone contributing to overdrive. It covers
repository layout, naming, error handling, testing and commit rules.

## Repository layout

Code is split **vertically by feature**. A feature is a self-contained slice
that owns its model, its persistence and the service exposed to the frontend.

```
main.go                 entry point (window, or the `hook` subcommand)
src/
  app/                  bootstrap and dependency wiring only
  domain/               pure entities shared by several features
  features/<name>/      service.go, repository.go, *_test.go, ...
  shared/<name>/        low-level helpers without business rules
frontend/src/app/
  core/                 runtime bridge, theme, shortcuts, application-wide stores
  shared/               presentational components without business state
  features/<name>/      components and the feature store (`<name>-store.ts`)
```

Forbidden:

- horizontal packages such as `models/`, `services/`, `handlers/`, `utils/`;
- a feature importing another feature;
- business logic in `src/app`, which only wires dependencies.

Allowed:

- a feature importing `src/domain` and `src/shared`;
- a feature consuming another feature through an interface it declares itself
  (ports and adapters), with the implementation wired in `src/app`;
- cross-feature notifications through `shared/eventbus`.

## Naming

Write full words. Abbreviations are banned except canonical initialisms.

Allowed initialisms: `ID`, `URL`, `HTTP`, `JSON`, `YAML`, `SQL`, `API`, `PTY`,
`CLI`, `MCP`, `SSH`, `UUID`, `OSC`.

| Banned | Use instead |
| --- | --- |
| `cfg`, `conf` | `configuration` |
| `repo` | `repository` |
| `wt` | `worktree` |
| `term`, `tty` | `terminal` |
| `msg` | `message` |
| `ctx` (outside Go's `context.Context` parameters) | `operationContext` |
| `btn`, `dlg` | `button`, `dialog` |
| `i`, `j` | `index`, `position` |
| `err` in TypeScript | `error` |

Go keeps the idiomatic `ctx context.Context` and `err error` names, which the
standard library and every linter expect.

### Files and symbols

- Go files use lower snake case: `worktree_client.go`.
- Angular files omit the `.component` suffix: `task-list-item.ts`,
  `task-list-item.html`, `task-list-item.css`.
- Exported Go identifiers carry a doc comment starting with the identifier.
- TypeScript constants global to a module use `UPPER_SNAKE_CASE`.

## Small components

- A component does one thing. If a template needs a comment to separate two
  parts, split it into two components.
- Aim for at most about 150 lines of template plus TypeScript.
- A template or styles of more than 10 lines go in their own file, never
  inline in the TypeScript. Such a component lives in a folder named after it:
  `task-list-item/task-list-item.ts`, `.html`, `.css` and `.spec.ts`.
  `component-structure.spec.ts` checks both.
- Components read state from stores and emit outputs; stores call the backend.
- Presentational components in `shared/` take inputs and emit outputs only.

## Readability

No magic values in expressions. Extract named constants:

```go
const terminalOutputFlushInterval = 16 * time.Millisecond
```

## Error handling

- Go: wrap errors with context and `%w`. Return typed failures from
  `shared/failures` when the frontend must react to a specific cause.
- Never swallow an error silently.
- TypeScript: components render a message, never a raw stack trace.

## Testing

- Tests live next to the code under test.
- Parsers (diffs, worktree lists, provider commands) use table-driven tests.
- Every bug fix ships with a regression test.

## Commits

Conventional Commits with a feature scope: `feat(worktrees): copy shared files`.
