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

/** A row of any files shown as a tree: a folder with the files within it, or a file. */
export type TreeRow<T> =
  | { kind: 'folder'; path: string; name: string; depth: number; items: T[] }
  | { kind: 'file'; item: T; depth: number };

/** Lays the changes out as a tree of folders, with the totals of each folder. */
export function changeRows(changes: FileChange[], collapsed: ReadonlySet<string>): ChangeRow[] {
  return treeRows(changes, collapsed).map((row) =>
    row.kind === 'file'
      ? { kind: 'file', change: row.item, depth: row.depth }
      : {
          kind: 'folder',
          path: row.path,
          name: row.name,
          depth: row.depth,
          files: row.items.length,
          additions: row.items.reduce((sum, change) => sum + change.additions, 0),
          deletions: row.items.reduce((sum, change) => sum + change.deletions, 0),
        },
  );
}

interface Folder<T> {
  name: string;
  path: string;
  folders: Map<string, Folder<T>>;
  files: T[];
}

/**
 * Lays the files out as a tree of folders, folders before files, each
 * sorted by name. A folder holding nothing but one folder joins it, as
 * `src/app`. The rows of a folder in `collapsed` are left out.
 */
export function treeRows<T extends { path: string }>(
  items: T[],
  collapsed: ReadonlySet<string>,
): TreeRow<T>[] {
  const root: Folder<T> = { name: '', path: '', folders: new Map(), files: [] };
  for (const item of items) {
    const parts = item.path.split('/');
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
    folder.files.push(item);
  }
  const rows: TreeRow<T>[] = [];
  addRows(root, 0, collapsed, rows);
  return rows;
}

function addRows<T extends { path: string }>(
  folder: Folder<T>,
  depth: number,
  collapsed: ReadonlySet<string>,
  rows: TreeRow<T>[],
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
    rows.push({ kind: 'folder', path: child.path, name, depth, items: filesOf(child) });
    if (!collapsed.has(child.path)) {
      addRows(child, depth + 1, collapsed, rows);
    }
  }
  const files = [...folder.files].sort((first, second) => first.path.localeCompare(second.path));
  for (const item of files) {
    rows.push({ kind: 'file', item, depth });
  }
}

function filesOf<T>(folder: Folder<T>): T[] {
  return [...folder.files, ...[...folder.folders.values()].flatMap(filesOf)];
}
