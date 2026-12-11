import type { FileChange } from '@backend/domain';

/** A row of the changes shown as a tree: a folder, or a file within one. */
export type ChangeRow =
  | {
      kind: 'folder';
      path: string;
      name: string;
      depth: number;
      additions: number;
      deletions: number;
      files: number;
    }
  | { kind: 'file'; change: FileChange; depth: number };

interface Folder {
  name: string;
  path: string;
  folders: Map<string, Folder>;
  files: FileChange[];
}

/**
 * Lays the changes out as a tree of folders, folders before files, each
 * sorted by name. A folder holding nothing but one folder joins it, as
 * `src/app`. The rows of a folder in `collapsed` are left out.
 */
export function changeRows(changes: FileChange[], collapsed: ReadonlySet<string>): ChangeRow[] {
  const root: Folder = { name: '', path: '', folders: new Map(), files: [] };
  for (const change of changes) {
    const parts = change.path.split('/');
    let folder = root;
    for (const part of parts.slice(0, -1)) {
      const path = folder.path ? `${folder.path}/${part}` : part;
      let child = folder.folders.get(part);
      if (!child) {
        child = { name: part, path, folders: new Map(), files: [] };
        folder.folders.set(part, child);
      }
      folder = child;
    }
    folder.files.push(change);
  }
  const rows: ChangeRow[] = [];
  addRows(root, 0, collapsed, rows);
  return rows;
}

function addRows(
  folder: Folder,
  depth: number,
  collapsed: ReadonlySet<string>,
  rows: ChangeRow[],
): void {
  const folders = [...folder.folders.values()].sort((first, second) =>
    first.name.localeCompare(second.name),
  );
  for (let child of folders) {
    let name = child.name;
    while (child.files.length === 0 && child.folders.size === 1) {
      child = [...child.folders.values()][0];
      name = `${name}/${child.name}`;
    }
    const files = filesOf(child);
    rows.push({
      kind: 'folder',
      path: child.path,
      name,
      depth,
      files: files.length,
      additions: files.reduce((sum, change) => sum + change.additions, 0),
      deletions: files.reduce((sum, change) => sum + change.deletions, 0),
    });
    if (!collapsed.has(child.path)) {
      addRows(child, depth + 1, collapsed, rows);
    }
  }
  const files = [...folder.files].sort((first, second) => first.path.localeCompare(second.path));
  for (const change of files) {
    rows.push({ kind: 'file', change, depth });
  }
}

function filesOf(folder: Folder): FileChange[] {
  return [...folder.files, ...[...folder.folders.values()].flatMap(filesOf)];
}
