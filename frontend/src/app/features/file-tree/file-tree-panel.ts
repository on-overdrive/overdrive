import { Component, effect, inject, untracked } from '@angular/core';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { ChangeFolder } from '@shared/diff/change-folder/change-folder';
import { STATUS_LETTERS } from '@shared/diff/diff-file/diff-file';
import { Icon } from '@shared/icon/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { FileTreeStore } from './file-tree-store';

/** The files of the worktree as a tree; a click opens one in a central tab. */
@Component({
  selector: 'app-file-tree-panel',
  imports: [TranslatePipe, ChangeFolder, Icon],
  template: `
    <input
      class="text-input filter"
      type="search"
      [placeholder]="'Filter files' | t"
      [attr.aria-label]="'Filter files' | t"
      [value]="tree.filter()"
      (input)="tree.filter.set($any($event.target).value)"
    />
    @if (tree.error()) {
      <p class="note">{{ tree.error() }}</p>
    }
    <div class="files">
      @for (
        row of tree.rows();
        track row.kind === 'folder' ? 'folder:' + row.path : row.item.path
      ) {
        @if (row.kind === 'folder') {
          <app-change-folder
            [style.margin-left.px]="row.depth * 14"
            [folder]="row"
            [collapsed]="!tree.filter().trim() && !tree.openFolders().has(row.path)"
            (toggled)="tree.toggleFolder(row.path)"
          />
        } @else {
          <button
            type="button"
            class="file"
            [style.margin-left.px]="row.depth * 14"
            [title]="row.item.path"
            (click)="open(row.item.path)"
          >
            <app-icon name="file" [size]="14" />
            <span class="name">{{ row.item.path.slice(row.item.path.lastIndexOf('/') + 1) }}</span>
            @if (row.item.change; as change) {
              <span class="status" [attr.data-status]="change.status">{{
                letters[change.status]
              }}</span>
            }
          </button>
        }
      } @empty {
        @if (tree.filter().trim()) {
          <p class="note">{{ 'No match' | t }}</p>
        }
      }
      @if (tree.truncated()) {
        <p class="note">{{ 'Results truncated' | t }}</p>
      }
    </div>
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      height: 100%;
      min-height: 0;
    }
    .filter {
      width: auto;
      flex: none;
      margin: var(--space-3);
    }
    .files {
      display: flex;
      flex: 1;
      flex-direction: column;
      min-height: 0;
      padding: 0 var(--space-3) var(--space-3);
      overflow: auto;
    }
    .file {
      display: flex;
      flex: none;
      align-items: center;
      gap: var(--space-3);
      min-width: 0;
      /* Past the chevron of the folders, so the icons line up. */
      padding: var(--space-2) var(--space-3) var(--space-2) calc(12px + 2 * var(--space-3));
      border: none;
      border-radius: var(--radius-sm);
      background: none;
      color: var(--color-text);
      font-size: var(--text-sm);
      text-align: left;
      cursor: pointer;
    }
    .file:hover {
      background: var(--color-hover);
      color: var(--color-text-strong);
    }
    .name {
      flex: 1;
      min-width: 0;
      overflow: hidden;
      font-family: var(--font-mono);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .status {
      color: var(--color-text-muted);
      font-family: var(--font-mono);
      font-size: var(--text-xs);
      font-weight: 600;
    }
    .status[data-status='added'],
    .status[data-status='untracked'] {
      color: var(--color-diff-addition-strong);
    }
    .note {
      margin: 0;
      padding: var(--space-3);
      color: var(--color-text-subtle);
    }
  `,
})
export class FileTreePanel {
  protected readonly tree = inject(FileTreeStore);
  protected readonly letters = STATUS_LETTERS;
  private readonly tasks = inject(TasksStore);
  private readonly changes = inject(WorktreeChangesStore);
  private readonly layouts = inject(LayoutsStore);

  constructor() {
    // The changes are watched: when they move, files may have come or gone.
    effect(() => {
      const taskId = this.tasks.selectedTask()?.id;
      this.changes.againstBase();
      if (taskId) {
        untracked(() => void this.tree.load(taskId));
      }
    });
  }

  protected open(path: string): void {
    const taskId = this.tasks.selectedTask()?.id;
    if (taskId) {
      void this.layouts.openFileTab(taskId, path, 1);
    }
  }
}
