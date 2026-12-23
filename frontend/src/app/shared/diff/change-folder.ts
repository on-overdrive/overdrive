import { Component, input, output } from '@angular/core';
import { Icon } from '@shared/icon';

/** What a folder shows; the files of a worktree have no counts of lines. */
interface FolderSummary {
  path: string;
  name: string;
  additions?: number;
  deletions?: number;
}

/** A folder of files shown as a tree, with the actions given inside it. */
@Component({
  selector: 'app-change-folder',
  imports: [Icon],
  template: `
    <button
      type="button"
      class="folder"
      [attr.aria-expanded]="!collapsed()"
      [title]="folder().path"
      (click)="toggled.emit()"
    >
      <app-icon [name]="collapsed() ? 'chevronRight' : 'chevronDown'" [size]="12" />
      <app-icon [name]="collapsed() ? 'folder' : 'folderOpen'" [size]="14" />
      <span class="folder-name">{{ folder().name }}</span>
      @if (folder().additions !== undefined) {
        <span class="folder-counts">
          <span class="additions">+{{ folder().additions }}</span>
          <span class="deletions">−{{ folder().deletions }}</span>
        </span>
      }
    </button>
    <ng-content />
  `,
  styles: `
    :host {
      display: flex;
      flex: none;
      align-items: center;
      min-width: 0;
    }
    .folder {
      display: flex;
      flex: 1;
      align-items: center;
      gap: var(--space-3);
      min-width: 0;
      padding: var(--space-2) var(--space-3);
      border: none;
      border-radius: var(--radius-sm);
      background: none;
      color: var(--color-text-muted);
      font-size: var(--text-sm);
      text-align: left;
      cursor: pointer;
    }

    .folder:hover {
      background: var(--color-hover);
      color: var(--color-text-strong);
    }

    .folder-name {
      flex: 1;
      min-width: 0;
      overflow: hidden;
      font-family: var(--font-mono);
      text-overflow: ellipsis;
      white-space: nowrap;
    }

    .folder-counts {
      display: flex;
      gap: var(--space-2);
      font-size: var(--text-xs);
      font-variant-numeric: tabular-nums;
    }

    .folder-counts .additions {
      color: var(--color-diff-addition-strong);
    }

    .folder-counts .deletions {
      color: var(--color-diff-deletion-strong);
    }
  `,
})
export class ChangeFolder {
  readonly folder = input.required<FolderSummary>();
  readonly collapsed = input(false);
  readonly toggled = output();
}
