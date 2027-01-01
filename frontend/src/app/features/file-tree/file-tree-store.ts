import { Injectable, computed, inject, signal } from '@angular/core';
import { FileChangeStatus, type FileChange } from '@backend/domain';
import { Service as ConversationsService } from '@backend/features/conversations';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { treeRows } from '@shared/diff/change-tree';
import { toggledFolder } from '@shared/diff/change-tree-preference';

/** The filter shows this many files at most: a worktree can hold thousands. */
const MAXIMUM_FILTERED_FILES = 200;

/** A file of the worktree, with its change since the base branch if any. */
export interface TreeFile {
  path: string;
  change?: FileChange;
}

/** The files of the task on screen, and the folders the user opened. */
@Injectable({ providedIn: 'root' })
export class FileTreeStore {
  private readonly changes = inject(WorktreeChangesStore);
  private taskId = '';
  private readonly listed = signal<string[]>([]);
  readonly openFolders = signal<ReadonlySet<string>>(new Set());
  readonly filter = signal('');
  readonly error = signal('');

  private readonly files = computed(() => worktreeFiles(this.listed(), this.changes.againstBase()));
  private readonly query = computed(() => this.filter().trim().toLowerCase());
  private readonly matches = computed(() =>
    this.files().filter((file) => file.path.toLowerCase().includes(this.query())),
  );
  readonly truncated = computed(
    () => this.query() !== '' && this.matches().length > MAXIMUM_FILTERED_FILES,
  );
  readonly rows = computed(() =>
    this.query()
      ? treeRows(this.matches().slice(0, MAXIMUM_FILTERED_FILES), new Set())
      : treeRows(this.files(), closedFolders(this.files(), this.openFolders())),
  );

  /** Reads the files of a task; another task than the last one starts afresh. */
  async load(taskId: string): Promise<void> {
    if (taskId !== this.taskId) {
      this.taskId = taskId;
      this.listed.set([]);
      this.openFolders.set(new Set());
      this.filter.set('');
      this.error.set('');
    }
    if (!inDesktopHost()) {
      return;
    }
    try {
      const listed = (await ConversationsService.Files(taskId)) ?? [];
      if (taskId === this.taskId) {
        this.listed.set(listed);
        this.error.set('');
      }
    } catch (error) {
      if (taskId === this.taskId) {
        this.error.set(readFailure(error).message);
      }
    }
  }

  toggleFolder(path: string): void {
    this.openFolders.set(toggledFolder(this.openFolders(), path));
  }
}

/**
 * The files listed, brought up to date with the changes: the backend reuses
 * its list for a while, and git still lists a file deleted but not staged.
 */
export function worktreeFiles(listed: string[], changes: FileChange[]): TreeFile[] {
  const files = new Map<string, TreeFile>();
  for (const path of listed) {
    if (!path.endsWith('/')) {
      files.set(path, { path });
    }
  }
  for (const change of changes) {
    if (change.status === FileChangeStatus.FileChangeStatusDeleted) {
      files.delete(change.path);
    } else if (change.status === FileChangeStatus.FileChangeStatusRenamed) {
      files.delete(change.previousPath);
    }
  }
  for (const change of changes) {
    if (change.status !== FileChangeStatus.FileChangeStatusDeleted) {
      files.set(change.path, { path: change.path, change });
    }
  }
  return [...files.values()];
}

/** Every folder of the files but the open ones. */
function closedFolders(files: TreeFile[], open: ReadonlySet<string>): Set<string> {
  const closed = new Set<string>();
  for (const { path } of files) {
    for (let end = path.indexOf('/'); end >= 0; end = path.indexOf('/', end + 1)) {
      const folder = path.slice(0, end);
      if (!open.has(folder)) {
        closed.add(folder);
      }
    }
  }
  return closed;
}
