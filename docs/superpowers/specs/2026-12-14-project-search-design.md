# Project search and file tabs: design

## Intent

Find a string across the files of the workspace on screen, then open the matching file in an editable tab inside
Overdrive, next to the terminal and agent tabs. The user wants to look at and touch code without leaving the app
for an external editor.

## Goals

- Search the text of every file in the selected workspace, with results grouped by file and line.
- Click a result: open that file in a new workspace tab, scrolled to the line, the match highlighted.
- Edit and save the file from that tab.
- File tabs live with the other tabs: same tab bar, drag and reorder, restored after a restart.

## Non-goals

- Replace and replace-all across files.
- Opening files from anywhere other than search results (file tree, quick-open by name). A later feature can reuse
  the tab.
- Language features (completion, go to definition, linting).
- Persisting unsaved text across restarts.

## Anti-goals

- Silently overwriting a file an agent just changed. Agents write to the same worktree at the same time; losing
  either side's edits makes the feature worse than no feature.
- Freezing the UI on a large repository.
- Reading or writing outside the workspace folder.

## Constraints

- Go + Wails v3 backend, Angular 22 zoneless with signal stores (`docs/conventions.md`).
- Vertical slices: features never import each other; they declare interfaces wired in `src/app`.
- Bindings in `frontend/bindings` are committed; regenerate with `wails3 task bindings`.
- Full words in names, no abbreviations.
- No new dependency: CodeMirror 6 (`@codemirror/*`, including `language-data` and `search`) is already installed
  and used by the diff viewer.

## Approaches

1. **File tab stored in the workspace layout (picked).** `domain.LayoutTab` gains an optional file path. File tabs
   sit in the same list as terminal tabs, persisted by the layouts repository, reordered by the existing drag code.
2. Frontend-only file tabs in a separate Angular store, shown in the same tab bar. Less Go work, but tabs vanish on
   restart and drag/reorder needs special cases to merge two lists.

Picked 1 because it reuses the tab bar, drag and persistence as they are.

## Decided

### Search

- **Where:** a new `search` tab in the right side panel, next to Changes, Commit, Graph and Sessions
  (`SidePanelTab` in `core/workspace/panels-store.ts`, tabs in `features/side-panel`). Shortcut `Ctrl+Shift+F`
  opens the side panel on that tab and focuses the input.
- **Scope:** the folder of the selected workspace: its worktree (`Task.WorktreePath`), or the project folder for the
  main workspace.
- **Options:** plain text by default, toggles for case-sensitive and regular expression.
- **Engine:** `git grep` on git projects (respects `.gitignore`, includes untracked non-ignored files, skips binary
  files). A Go walk of the folder for non-git projects, skipping binary files and `.git`.
- **Results:** grouped by file (relative path), each line with its number and the line text, match highlighted.
  Collapsible per file. Capped (see builder calls) with a "results truncated" note.
- Search runs as the user types, debounced; a newer query cancels the previous one.

### File tab

- `domain.LayoutTab` gets an optional `FilePath` (relative to the workspace folder). A tab with a file path has no
  panes; `Validate` accepts an empty root for it.
- The tab shows a file icon and the file name; full relative path in the tooltip.
- Opening a file already open in the workspace focuses its tab and scrolls to the line instead of opening a second
  one.
- Content shown in CodeMirror with the language picked from the file name (`language-data`), theme matching the
  app.

### Editing and saving

- `Ctrl+S` saves. The tab shows a dot while there are unsaved edits.
- Closing a tab with unsaved edits asks for confirmation (reuse `workspace-shell/confirmation-dialog`).
- **Changes on disk** (an agent or anything else writes the file):
  - no unsaved edits: reload silently, keeping the scroll position;
  - unsaved edits: banner on the tab, "The file changed on disk", with *Reload* (drop mine) and *Keep mine* (next
    save overwrites).
- Saving checks the file did not change since it was last read (compare modification time or content hash sent back
  with the read); if it did, show the same banner instead of overwriting.
- File deleted on disk: banner "The file was deleted"; saving recreates it.

### Backend

- A new feature slice (for example `src/features/files`) with a service bound to Wails:
  - `Search(taskID, query, caseSensitive, regularExpression)` returning matches;
  - `Read(taskID, path)` returning content plus a version (modification time or hash);
  - `Write(taskID, path, content, expectedVersion)` failing with a distinct error when the version no longer matches.
- Every path is resolved against the workspace folder and rejected if it escapes it (`..`, absolute paths, symlinks
  pointing outside).
- How the service finds a task's folder follows the existing pattern (the conversations completions service already
  resolves a task's worktree).

## Left to the builder

- Exact result cap and debounce delay (suggest 1000 matches, 200 files, 250 ms).
- How changes on disk reach the tab: reuse an existing file watcher or worktree change event if there is one,
  otherwise poll the open file's version on window focus and every few seconds.
- Maximum file size for the tab (suggest refuse above a few MB with a message) and how binary files are refused.
- Line endings and encoding: keep the file's original line endings on save; treat files as UTF-8.
- Which slice owns the file tab component on the frontend (likely a new `features/file-editor`, wired into
  `task-view`), within the "features never import each other" rule.
