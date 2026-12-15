import { Injectable, signal } from '@angular/core';

/** Remembers whether the changes show as a tree of folders. */
const TREE_STORAGE_KEY = 'overdrive.changes-tree';

/**
 * Whether files show as a tree of folders or as a list, the same in the
 * changes of a task, in those to commit, in its review and in the search.
 */
@Injectable({ providedIn: 'root' })
export class ChangeTreePreference {
  readonly tree = signal(readTree());

  toggle(): void {
    this.tree.update((tree) => !tree);
    try {
      localStorage.setItem(TREE_STORAGE_KEY, String(this.tree()));
    } catch {
      // Without storage, the choice lasts until the window closes.
    }
  }
}

function readTree(): boolean {
  try {
    return localStorage.getItem(TREE_STORAGE_KEY) === 'true';
  } catch {
    return false;
  }
}

/** Collapses or expands a folder of a tree, in the set of collapsed ones. */
export function toggledFolder(collapsed: ReadonlySet<string>, path: string): Set<string> {
  const folders = new Set(collapsed);
  if (folders.has(path)) {
    folders.delete(path);
  } else {
    folders.add(path);
  }
  return folders;
}
