import { Component, inject, input, output, signal } from '@angular/core';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import type { DropPlace } from '@core/workspace/bot-order';
import { Autofocus } from '@shared/autofocus';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon';
import type { ConversationFolder } from './conversation-arrangement';
import { ConversationOrganizerStore } from './conversation-organizer-store';

/**
 * A folder of conversations: its title folds and unfolds it, takes the
 * conversations dropped on it, and has a menu to rename or delete it. The
 * conversations are projected.
 */
@Component({
  selector: 'app-conversation-folder',
  imports: [TranslatePipe, Icon, Autofocus],
  host: {
    draggable: 'true',
    '[class.over]': 'over()',
    '(dragstart)': 'startDrag($event)',
    '(dragover)': 'dragOver($event)',
    '(dragleave)': 'over.set(false)',
    '(drop)': 'drop($event)',
    '(contextmenu)': 'openMenu($event)',
  },
  template: `
    <div class="head">
      @if (renaming()) {
        <input
          class="rename"
          autofocus
          [attr.aria-label]="'Name of the folder' | t"
          [value]="folder().name"
          (keydown.enter)="$any($event.target).blur()"
          (keydown.escape)="renaming.set(false)"
          (blur)="finishRename($any($event.target).value)"
        />
      } @else {
        <button
          type="button"
          class="toggle"
          [attr.aria-expanded]="!folder().collapsed"
          (click)="toggled.emit()"
        >
          <app-icon [name]="folder().collapsed ? 'chevronRight' : 'chevronDown'" [size]="12" />
          <app-icon [name]="folder().collapsed ? 'folder' : 'folderOpen'" [size]="14" />
          <span class="name">{{ folder().name }}</span>
          <span class="count">{{ count() }}</span>
        </button>
      }
    </div>
    @if (!folder().collapsed) {
      <div class="members"><ng-content /></div>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      border-radius: var(--radius-md);
    }
    :host(.over) {
      background: var(--color-accent-soft);
      box-shadow: inset 0 0 0 1px var(--color-accent);
    }
    .toggle {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      width: 100%;
      padding: var(--space-2) var(--space-4);
      border: none;
      border-radius: var(--radius-md);
      background: none;
      color: var(--color-text-muted);
      font: inherit;
      text-align: start;
      cursor: pointer;
    }
    .toggle:hover {
      background: var(--color-hover);
      color: var(--color-text-strong);
    }
    .name {
      flex: 1;
      overflow: hidden;
      font-weight: 600;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .count {
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
    .rename {
      width: 100%;
      padding: var(--space-2) var(--space-3);
      border: 1px solid var(--color-accent);
      border-radius: var(--radius-sm);
      background: var(--color-background);
      color: var(--color-text-strong);
      font: inherit;
      outline: none;
    }
    .members {
      display: flex;
      flex-direction: column;
      gap: var(--space-1);
      padding-inline-start: var(--space-4);
    }
  `,
})
export class ConversationFolderView {
  readonly folder = input.required<ConversationFolder>();
  readonly count = input(0);
  readonly toggled = output<void>();
  readonly renamed = output<string>();
  readonly deleted = output<void>();
  /** A conversation dropped on the folder, by its terminal id. */
  readonly received = output<string>();
  /** A folder dropped next to this one. */
  readonly folderDropped = output<{ folderId: string; place: DropPlace }>();

  private readonly organizer = inject(ConversationOrganizerStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly i18n = inject(I18nStore);
  protected readonly renaming = signal(false);
  protected readonly over = signal(false);
  /** The folder being dragged, which shares the drag of the conversations. */
  private static dragged: string | undefined;

  protected startDrag(event: DragEvent): void {
    if ((event.target as HTMLElement).closest('app-bot-conversation-item')) {
      return;
    }
    ConversationFolderView.dragged = this.folder().id;
    event.dataTransfer?.setData('text/plain', this.folder().id);
  }

  protected dragOver(event: DragEvent): void {
    if (this.organizer.dragging() || ConversationFolderView.dragged) {
      event.preventDefault();
      this.over.set(true);
    }
  }

  protected drop(event: DragEvent): void {
    this.over.set(false);
    const folderId = ConversationFolderView.dragged;
    const terminalId = this.organizer.dragging();
    ConversationFolderView.dragged = undefined;
    if (terminalId) {
      event.preventDefault();
      this.received.emit(terminalId);
    } else if (folderId && folderId !== this.folder().id) {
      event.preventDefault();
      const box = (event.currentTarget as HTMLElement).getBoundingClientRect();
      this.folderDropped.emit({
        folderId,
        place: event.clientY < box.top + box.height / 2 ? 'before' : 'after',
      });
    }
  }

  protected openMenu(event: MouseEvent): void {
    this.contextMenu.openAt(event, [
      { label: this.i18n.t('Rename the folder'), icon: 'edit', run: () => this.renaming.set(true) },
      {
        label: this.i18n.t(this.folder().collapsed ? 'Unfold' : 'Fold'),
        icon: this.folder().collapsed ? 'expandAll' : 'collapseAll',
        run: () => this.toggled.emit(),
      },
      {},
      {
        label: this.i18n.t('Delete the folder'),
        icon: 'trash',
        tone: 'danger',
        run: () => this.deleted.emit(),
      },
    ]);
  }

  protected finishRename(name: string): void {
    if (!this.renaming()) {
      return;
    }
    this.renaming.set(false);
    if (name.trim() && name.trim() !== this.folder().name) {
      this.renamed.emit(name.trim());
    }
  }
}
