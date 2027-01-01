import { Component, inject, input, output, signal } from '@angular/core';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import type { DropPlace } from '@core/workspace/bot-order';
import { Autofocus } from '@shared/autofocus';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { Icon } from '@shared/icon/icon';
import type { Folder } from '@backend/features/bots';
import { ConversationOrganizerStore } from '../conversation-organizer-store';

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
  templateUrl: './conversation-folder.html',
  styleUrl: './conversation-folder.css',
})
export class ConversationFolderView {
  readonly folder = input.required<Folder>();
  readonly collapsed = input(false);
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
        label: this.i18n.t(this.collapsed() ? 'Unfold' : 'Fold'),
        icon: this.collapsed() ? 'expandAll' : 'collapseAll',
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
