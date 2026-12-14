# Project search and file tabs Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Search text across the selected workspace's files from a side-panel tab, and open a match in an editable file tab among the terminal tabs.

**Architecture:** A new Go feature slice `src/features/files` (search with `git grep` or a folder walk, read and write with a version check, every path confined to the workspace folder). `domain.LayoutTab` gains `FilePath`, so file tabs are stored, ordered and restored like terminal tabs. On the frontend, a `file-editor` feature renders the file tab with the existing CodeMirror setup, and a `project-search` feature adds the `search` side-panel tab.

**Tech Stack:** Go 1.x + Wails v3, Angular 22 (zoneless, signals), CodeMirror 6 (already installed), vitest, Go `testing` with `src/shared/gittest`.

**Spec:** `docs/superpowers/specs/2026-12-14-project-search-design.md`

## Global Constraints

- Read `docs/conventions.md`; full words only (allowed initialisms: ID, URL, HTTP, JSON, YAML, SQL, API, PTY, CLI, MCP, SSH, UUID, OSC).
- Go features never import each other; they declare the interfaces they consume (ports), implemented by adapters in `src/app`.
- No new dependency. CodeMirror packages already in `frontend/package.json` only.
- Bindings in `frontend/bindings` are committed; run `wails3 task bindings` after changing a bound Go type or method.
- No JavaScript or CSS inline in HTML templates beyond what sibling components already do (the repository uses inline `template`/`styles` in components; follow the file you edit).
- No mocks in tests: Go tests use real temporary folders and git repositories (`gittest.NewRepository`, `gittest.WriteFile`); frontend tests test pure functions.
- Commits: Conventional Commits, French subject, feature scope, e.g. `feat(files): chercher un texte dans le dossier du workspace`.
- Result caps: 1000 matches, 200 files; search debounce 250 ms; refuse files above 5 MB.
- Verification before each commit: `wails3 task test` and `wails3 task lint`.

## Review Focus

1. **A path escaping the workspace** (`../secret`, `C:\Windows\x`, a symlink to outside) must be refused by `Read` and `Write`, never read or written. Test in Task 2.
2. **An agent rewrites the file while the tab has unsaved edits**: saving must fail with a conflict, not overwrite. Test in Task 2 (`Write` with a stale version) and the banner in Task 5.
3. **A saved layout holding a file tab** must come back after restart, not be replaced by the default layout because `Validate` rejects the empty root. Test in Task 1.
4. **A regex the user is still typing** (`foo(`) must show "invalid expression", not an error toast or a crash. Test in Task 2.
5. **A file with CRLF line endings** must keep CRLF after a save. Test in Task 2.

---

### Task 1: File tabs in the layout

**Files:**
- Modify: `src/domain/terminal_layout.go` (`LayoutTab`, `TerminalLayout.Validate`)
- Test: `src/domain/domain_test.go`
- Regenerate: `frontend/bindings` (`wails3 task bindings`)

**Interfaces:**
- Produces: `domain.LayoutTab.FilePath string` with JSON `filePath,omitempty`, a path relative to the workspace folder with forward slashes. A tab with a non-empty `FilePath` holds no panes: its `Root` is the zero `LayoutNode`. TypeScript: `LayoutTab.filePath?: string`.

- [ ] **Step 1: Write the failing tests** in `src/domain/domain_test.go`

```go
func TestLayoutWithAFileTabIsValid(t *testing.T) {
	layout := TerminalLayout{TaskID: "task", Tabs: []LayoutTab{{ID: "tab", Title: "main.go", FilePath: "src/main.go"}}}
	if err := layout.Validate(); err != nil {
		t.Fatalf("expected a file tab to be valid, got %v", err)
	}
}

func TestFileTabWithPanesIsInvalid(t *testing.T) {
	pane := LayoutNode{Kind: LayoutNodeKindPane, PaneID: "pane"}
	layout := TerminalLayout{TaskID: "task", Tabs: []LayoutTab{{ID: "tab", FilePath: "a.go", Root: pane}}}
	if layout.Validate() == nil {
		t.Fatal("expected a file tab holding panes to be invalid")
	}
}
```

Also extend the layouts repository round trip in `src/features/layouts/layouts_test.go`: save a layout with one terminal tab and one file tab, `Service.Get` returns both, the file tab keeping `FilePath`.

- [ ] **Step 2: Run** `go test ./src/domain/ ./src/features/layouts/` and expect the new tests to FAIL (unknown field `FilePath`).
- [ ] **Step 3: Implement.** Add `FilePath` to `LayoutTab`; in `Validate`, a tab with `FilePath != ""` is valid when `Root.Kind == ""` and invalid otherwise; other tabs validate their root as today.
- [ ] **Step 4: Run** the same tests: PASS. Run `wails3 task bindings`; `frontend/bindings/.../domain/models.ts` now has `filePath`.
- [ ] **Step 5: Commit** `feat(layouts): garder des onglets de fichier dans la disposition`

---

### Task 2: Files service (search, read, write)

**Files:**
- Create: `src/features/files/service.go`, `src/features/files/search.go`, `src/features/files/paths.go`, `src/features/files/ports.go`
- Test: `src/features/files/files_test.go`
- Modify: `src/app/services.go` (field `Files` + construction), `src/app/application.go` (`application.NewService(featureServices.Files)`), `src/app/conversation_adapters.go` (reuse `conversationWorktrees` or add an equivalent `fileWorktrees` adapter over `tasks.Repository`)
- Regenerate: `frontend/bindings`

**Interfaces:**
- Consumes: port `type Worktrees interface { WorktreePath(taskID string) (string, error) }` (same shape as the conversations port; the main workspace's `WorktreePath` is the project folder).
- Produces (bound to Wails):
  - `func (service *Service) Search(taskID string, query Query) (SearchResult, error)`
  - `type Query struct { Text string; CaseSensitive bool; RegularExpression bool }` (JSON `text`, `caseSensitive`, `regularExpression`)
  - `type SearchResult struct { Files []FileMatches; Truncated bool }`
  - `type FileMatches struct { Path string; Lines []LineMatch }` (path relative, forward slashes)
  - `type LineMatch struct { Number int; Text string; Start int; End int }` (1-based line; `Start`/`End` are character offsets of the first match in `Text`)
  - `func (service *Service) Read(taskID string, path string) (FileContent, error)`; `type FileContent struct { Text string; Version string }`
  - `func (service *Service) Write(taskID string, path string, text string, expectedVersion string) (string, error)` returns the new version
  - `func (service *Service) Version(taskID string, path string) (string, error)` returns `""` when the file no longer exists
  - Errors: `failures.KindInvalidInput` for an invalid regular expression ("invalid expression"), a path outside the workspace, a binary file or a file above 5 MB; `failures.KindConflict` when `expectedVersion` differs from the file's current version; `failures.KindNotFound` from `Read` on a missing file. `Write` with `expectedVersion == ""` creates the file only if it does not exist (the "deleted on disk, save recreates" case).

- [ ] **Step 1: Write the failing tests** in `files_test.go`, each on a real folder (`gittest.NewRepository(t)` for git, `t.TempDir()` for a plain folder), with a `fakeWorktrees` map returning the folder (a plain struct, not a mock framework):
  - `TestSearchFindsTheLinesOfEveryFileInAGitRepository`: files `a.go` ("hello world"), `sub/b.go` ("say Hello"), ignored `build/c.go` listed in `.gitignore`; query `hello` case-insensitive returns `a.go` line 1 and `sub/b.go` line 1, not `build/c.go`.
  - `TestSearchIncludesUntrackedFiles`: an untracked, non-ignored file matches.
  - `TestSearchRespectsCaseSensitivity`: `Hello` case-sensitive returns only `sub/b.go`.
  - `TestSearchWalksAFolderOutsideGit`: plain folder with `.git`-less files and a binary file (contains `\x00`); text file matches, binary does not.
  - `TestSearchReportsAnInvalidRegularExpression`: query `foo(` with `RegularExpression: true` returns `failures.Is(err, failures.KindInvalidInput)`.
  - `TestSearchStopsAtTheCap`: 1001 matching lines in one file give 1000 lines and `Truncated == true`.
  - `TestReadAndWriteRefusePathsOutsideTheWorkspace`: `../outside.txt`, an absolute path, and a symlink inside the folder pointing outside (skip the symlink case with `t.Skip` when `os.Symlink` fails on Windows without privilege) all return `KindInvalidInput`.
  - `TestWriteRefusesAStaleVersion`: `Read`, change the file on disk, `Write` with the old version returns `KindConflict` and the disk content is the changed one.
  - `TestWriteKeepsWindowsLineEndings`: file `"a\r\nb\r\n"`, `Read` text sent back with a third line added using `\n`, after `Write` the disk content is `"a\r\nb\r\nc\r\n"`.
  - `TestWriteWithoutVersionCreatesAMissingFileOnly`: on a missing path it creates the file; on an existing one it returns `KindConflict`.
- [ ] **Step 2: Run** `go test ./src/features/files/`: FAIL (package missing).
- [ ] **Step 3: Implement.**
  - `paths.go`: `func resolveInside(folder string, path string) (string, error)` rejects absolute paths and anything whose `filepath.EvalSymlinks` result (of the file, or of its parent when the file does not exist yet) is not under `filepath.EvalSymlinks(folder)`.
  - `search.go`: git projects (detect with `git rev-parse --is-inside-work-tree` through `gitcommand.Runner`) run `git grep -n -I --no-color --untracked --column` plus `-i` unless case-sensitive, `-F` unless regular expression (`-E` otherwise), `-e <text>`; parse `path:line:column:text`. Exit code 1 with empty output means no match, not an error. An invalid regex (git exits 128 / reports "Invalid") maps to `KindInvalidInput`. Non-git folders walk with `filepath.WalkDir`, skip `.git` and files whose first 8000 bytes contain `\x00`, compile the query with `regexp` (`regexp.QuoteMeta` for plain text, `(?i)` prefix when not case-sensitive). Stop at 1000 lines or 200 files and set `Truncated`.
  - `service.go`: version is `strconv.FormatInt(info.ModTime().UnixNano(), 10) + "-" + strconv.FormatInt(info.Size(), 10)`. `Write` converts `\n` to `\r\n` when the file on disk contains `\r\n`, writes to a temp file in the same folder then `os.Rename`, and returns the new version.
  - Wire the service in `src/app` (Files field, construction with the worktrees adapter, `application.NewService`).
- [ ] **Step 4: Run** `go test ./src/features/files/ ./src/app/`: PASS. Run `wails3 task bindings`.
- [ ] **Step 5: Commit** `feat(files): chercher, lire et écrire les fichiers d'un workspace`

---

### Task 3: Open a file tab and show it

**Files:**
- Modify: `frontend/src/app/features/layout/layouts-store.ts` (new `openFileTab`), `frontend/src/app/features/layout/tab-operations.ts` (new `fileTab`), `frontend/src/app/features/task-view/workspace-tabs.html` + `workspace-tabs.ts` (icon, title, close), `frontend/src/app/features/task-view/task-view.ts` (render the file tab)
- Create: `frontend/src/app/features/file-editor/file-tab-view.ts` (component shell, filled in Task 4)
- Test: `frontend/src/app/features/layout/tab-operations.spec.ts` (create if missing)

**Interfaces:**
- Consumes: `LayoutTab.filePath` (Task 1).
- Produces:
  - `export function fileTab(layout: TerminalLayout, filePath: string): LayoutTab | undefined` in `tab-operations.ts`: the tab already showing that file.
  - `LayoutsStore.openFileTab(taskId: string, filePath: string, line: number): Promise<void>`: selects the existing tab for the file or adds `{ id, title: <file name>, filePath, root: { kind: '' } }`, then sets `LayoutsStore.revealedLine = signal<{ taskId: string; filePath: string; line: number; count: number } | undefined>` so the editor scrolls even when the tab was already open.
  - `<app-file-tab-view [task]="task" [filePath]="path" />` rendered by `task-view` instead of `app-layout-tree` when the active tab has a `filePath`.

- [ ] **Step 1: Write the failing test** `fileTab finds the tab showing a file and ignores terminal tabs` (layout with a terminal tab and a file tab for `src/a.ts`; `fileTab(layout, 'src/a.ts')?.id` is the file tab's id; `fileTab(layout, 'src/b.ts')` is undefined).
- [ ] **Step 2: Run** `cd frontend && npx vitest run src/app/features/layout/tab-operations.spec.ts`: FAIL.
- [ ] **Step 3: Implement** `fileTab`, `openFileTab`, the tab bar (file icon `file` from the icon set, `tab.title`, `title` attribute = `filePath`, no status dot; closing a file tab closes no terminal since `closeTab` returns no panes) and the `task-view` branch. `agentOf`/`titleOf` already return the plain title for a tab without panes.
- [ ] **Step 4: Run** the spec: PASS. Run `wails3 task test`.
- [ ] **Step 5: Commit** `feat(task-view): ouvrir un fichier dans un onglet du workspace`

---

### Task 4: Edit and save in the file tab

**Files:**
- Create: `frontend/src/app/features/file-editor/file-editor-store.ts`, `frontend/src/app/features/file-editor/file-language.ts`
- Modify: `frontend/src/app/features/file-editor/file-tab-view.ts`, `frontend/src/app/shared/code-editor-setup.ts` (`MountedEditor` gains `scrollToLine(line: number): void` (scrolls the line to the middle and selects it, so the match is highlighted) and `setLanguageExtension(extension: Extension): void`), `frontend/src/app/features/task-view/workspace-tabs.html` (unsaved dot)
- Test: `frontend/src/app/features/file-editor/file-language.spec.ts`

**Interfaces:**
- Consumes: `FilesService.Read`, `FilesService.Write` (Task 2 bindings), `LayoutsStore.revealedLine` (Task 3), `mountEditor` from `@shared/code-editor-setup`.
- Produces:
  - `FileEditorStore` (root-provided) keyed by `${taskId}:${filePath}`: `text`, `savedText`, `version` signals per entry; `isDirty(taskId, filePath): boolean`; `load(taskId, filePath): Promise<void>`; `edit(taskId, filePath, text): void`; `save(taskId, filePath): Promise<'saved' | 'conflict'>`; `forget(taskId, filePath): void`.
  - `export function languageFor(filePath: string): Promise<Extension>` in `file-language.ts`, using `LanguageDescription.matchFilename(languages, filePath)` from `@codemirror/language-data`, `[]` when no language matches.

- [ ] **Step 1: Write the failing tests** in `file-language.spec.ts`: `languageFor('src/main.go')` resolves to a non-empty extension; `languageFor('notes.unknownextension')` resolves to `[]`.
- [ ] **Step 2: Run** `npx vitest run src/app/features/file-editor/`: FAIL.
- [ ] **Step 3: Implement.** `file-tab-view` loads through the store, mounts the editor, applies `languageFor`, scrolls on `revealedLine` changes for its file, saves on `Mod+S` (`matchesShortcut` from core shortcuts), shows a toast on a failed save other than a conflict. Files refused by `Read` (binary, above 5 MB) show an `app-empty-state` with the error message. The tab bar shows a dot after the title while `isDirty`.
- [ ] **Step 4: Run** the spec: PASS. Run `wails3 task test`.
- [ ] **Step 5: Commit** `feat(file-editor): modifier et enregistrer un fichier dans son onglet`

---

### Task 5: Changes on disk and closing unsaved

**Files:**
- Modify: `frontend/src/app/features/file-editor/file-editor-store.ts`, `frontend/src/app/features/file-editor/file-tab-view.ts`, `frontend/src/app/features/task-view/workspace-tabs.ts` (confirm on close)
- Create: `frontend/src/app/features/file-editor/disk-change.ts`
- Test: `frontend/src/app/features/file-editor/disk-change.spec.ts`

**Interfaces:**
- Consumes: `FilesService.Version` (Task 2), `ConfirmationStore` from `@core/dialogs/confirmation-store`.
- Produces: `export function reactionToDiskVersion(state: { version: string; dirty: boolean }, diskVersion: string): 'none' | 'reload' | 'changedBanner' | 'deletedBanner'` (equal versions: `none`; `""` on disk: `deletedBanner`; different and clean: `reload`; different and dirty: `changedBanner`).

- [ ] **Step 1: Write the failing tests** covering the four outcomes of `reactionToDiskVersion`.
- [ ] **Step 2: Run** `npx vitest run src/app/features/file-editor/disk-change.spec.ts`: FAIL.
- [ ] **Step 3: Implement.** While a file tab is on screen, call `FilesService.Version` every 2 seconds and on window focus, and apply the reaction: `reload` re-reads and keeps the scroll position; `changedBanner` shows "The file changed on disk" with *Reload* (re-read, drop edits) and *Keep mine* (adopt the disk version as `version`, so the next save overwrites); `deletedBanner` shows "The file was deleted" (saving sends `expectedVersion: ""` and recreates it). A save answered `'conflict'` shows the changed banner. Closing a dirty file tab asks `ConfirmationStore.confirm` ("Close without saving?", confirm label "Close") and calls `FileEditorStore.forget` on close.
- [ ] **Step 4: Run** the spec: PASS. Run `wails3 task test`.
- [ ] **Step 5: Commit** `feat(file-editor): prévenir quand le fichier change sur le disque`

---

### Task 6: Search side-panel tab

**Files:**
- Create: `frontend/src/app/features/project-search/project-search-panel.ts`, `frontend/src/app/features/project-search/search-highlight.ts`
- Modify: `frontend/src/app/core/workspace/panels-store.ts` (`SidePanelTab` gains `'search'`, plus `searchFocusRequest = signal(0)`), `frontend/src/app/features/side-panel/side-panel.ts` (`ALL_TABS`, tab definition with icon `search`, `@case ('search')`, available for git and plain folders), `frontend/src/app/features/workspace-shell/workspace-commands.ts` (command)
- Test: `frontend/src/app/features/project-search/search-highlight.spec.ts`

**Interfaces:**
- Consumes: `FilesService.Search` (Task 2), `LayoutsStore.openFileTab` (Task 3), `TasksStore.selectedTask`.
- Produces: `export function splitAtMatch(line: LineMatch): { before: string; match: string; after: string }`; command `{ identifier: 'search.open', title: 'Search in the workspace', group: 'General', icon: 'search', shortcut: 'Mod+Shift+F' }` opening the side panel on `search` and bumping `searchFocusRequest`.

- [ ] **Step 1: Write the failing tests** for `splitAtMatch`: `{ text: 'say Hello there', start: 4, end: 9 }` gives `say `, `Hello`, ` there`; a match at offset 0 gives an empty `before`.
- [ ] **Step 2: Run** `npx vitest run src/app/features/project-search/`: FAIL.
- [ ] **Step 3: Implement** the panel: input (focused on `searchFocusRequest`), case and regex toggle buttons, search 250 ms after the last keystroke, a newer query discards older answers (compare a request counter), results grouped by file (collapsible, match count), each line `number` + `splitAtMatch` with the match in a `<mark>`, "Results truncated" note when `truncated`, "Invalid expression" text for `KindInvalidInput` instead of a toast, empty state when no workspace is selected. Clicking a line calls `openFileTab(task.id, file.path, line.number)`.
- [ ] **Step 4: Run** the spec: PASS. Run `wails3 task test` and `wails3 task lint`.
- [ ] **Step 5: Manual check** with `"$OVERDRIVE_CLI" app run`: `Ctrl+Shift+F`, search a word, click a line, the file opens at the line, edit, `Ctrl+S`, edit the file from a terminal, see the reload.
- [ ] **Step 6: Commit** `feat(project-search): chercher un texte dans le workspace depuis le panneau latéral`
