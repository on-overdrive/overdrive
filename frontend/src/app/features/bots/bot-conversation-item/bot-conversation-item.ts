import { Component, computed, inject, input, output, signal } from '@angular/core';
import { TaskStatus } from '@backend/domain';
import type { Bot, Conversation } from '@backend/features/bots';
import { ContextMenuStore, type MenuItem } from '@core/dialogs/context-menu-store';
import { moodOfStatus } from '@core/workspace/bots-store';
import { Autofocus } from '@shared/autofocus';
import { BotPortrait } from '../bot-portrait';
import { Icon } from '@shared/icon/icon';
import { IconButton } from '@shared/icon-button/icon-button';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { timeSince } from '@shared/time-since';
import { MOOD_LABELS } from '../bot-list/bot-list';
import { dayLabelOf } from '../conversation-days';
import { ConversationOrganizerStore } from '../conversation-organizer-store';

/**
 * A conversation with a bot in its list: the face the bot makes in it, its
 * title and where it stands.
 */
@Component({
  selector: 'app-bot-conversation-item',
  imports: [Autofocus, BotPortrait, Icon, IconButton, TranslatePipe],
  host: {
    draggable: 'true',
    '(dragstart)': 'dragStarted($event)',
    '(dragend)': 'organizer.dragging.set(undefined)',
    '(contextmenu)': 'openMenu($event)',
    '[class.selected]': 'selected()',
    '[class.ended]': '!conversation().running',
    '[class.dragged]': 'organizer.dragging() === conversation().terminalId',
  },
  templateUrl: './bot-conversation-item.html',
  styleUrl: './bot-conversation-item.css',
})
export class BotConversationItem {
  readonly bot = input.required<Bot>();
  readonly conversation = input.required<Conversation>();
  /** The status of the agent of the conversation. */
  readonly status = input.required<TaskStatus>();
  readonly selected = input(false);
  readonly picked = output<void>();
  readonly renamed = output<string>();
  readonly removed = output<void>();
  readonly pinned = input(false);
  /** The text around the match of a search. */
  readonly excerpt = input('');
  /** The folders to move the conversation into, and the one it is in. */
  readonly folders = input<{ id: string; name: string }[]>([]);
  readonly folderId = input<string | undefined>(undefined);
  readonly pinToggled = output<void>();
  /** The folder to move to; none takes the conversation out of its folder. */
  readonly movedTo = output<string | undefined>();
  readonly newFolderAsked = output<void>();

  private readonly i18n = inject(I18nStore);
  protected readonly organizer = inject(ConversationOrganizerStore);
  private readonly contextMenu = inject(ContextMenuStore);
  protected readonly renaming = signal(false);

  /** A conversation that ended sleeps; one at its prompt is awake. */
  protected readonly mood = computed(() => {
    if (!this.conversation().running) {
      return 'sleeping';
    }
    return this.status() === TaskStatus.TaskStatusIdle ? 'idle' : moodOfStatus(this.status());
  });
  /** Where the conversation stands, when there is something to tell. */
  protected readonly state = computed(() => {
    if (!this.conversation().running || this.status() === TaskStatus.TaskStatusIdle) {
      return '';
    }
    // The user has not looked at it since the turn ended.
    return this.status() === TaskStatus.TaskStatusCompleted
      ? 'New answer'
      : MOOD_LABELS[this.mood()];
  });
  /** When its last message was written: its agent starts again with the application. */
  protected readonly when = computed(() => {
    const lastActivityAt = this.conversation().lastActivityAt;
    const language = this.i18n.language();
    // Its group already says "Yesterday": the time tells more.
    return dayLabelOf(lastActivityAt) === 'Yesterday'
      ? new Date(lastActivityAt).toLocaleTimeString(language, {
          hour: 'numeric',
          minute: '2-digit',
        })
      : timeSince(lastActivityAt, language);
  });

  protected dragStarted(event: DragEvent): void {
    this.organizer.dragging.set(this.conversation().terminalId);
    event.dataTransfer?.setData('text/plain', this.conversation().terminalId);
  }

  /** The menu does what a drag does, and more, for the keyboard and the pointer alike. */
  protected openMenu(event: MouseEvent): void {
    const t = (text: string, values?: Record<string, string>) => this.i18n.t(text, values);
    this.contextMenu.openAt(event, [
      {
        label: t(this.pinned() ? 'Unpin the conversation' : 'Pin the conversation'),
        icon: this.pinned() ? 'unpin' : 'pin',
        run: () => this.pinToggled.emit(),
      },
      {},
      ...this.folderItems(t),
      ...(this.folderId()
        ? [
            {
              label: t('Take out of the folder'),
              icon: 'discard' as const,
              run: () => this.movedTo.emit(undefined),
            },
          ]
        : []),
      {},
      { label: t('Rename the conversation'), icon: 'edit', run: () => this.renaming.set(true) },
      {
        label: t('Delete the conversation'),
        icon: 'trash',
        tone: 'danger',
        run: () => this.removed.emit(),
      },
    ]);
  }

  /**
   * The folder entries of the menu: a submenu that moves the conversation to
   * another folder or a new one, or that entry alone without other folders.
   */
  private folderItems(t: (text: string) => string): MenuItem[] {
    const others = this.folders().filter((folder) => folder.id !== this.folderId());
    const newFolder: MenuItem = {
      label: t(others.length === 0 ? 'Move to a new folder…' : 'New folder…'),
      icon: 'folderPlus',
      run: () => this.newFolderAsked.emit(),
    };
    if (others.length === 0) {
      return [newFolder];
    }
    return [
      {
        label: t('Move to folder'),
        icon: 'folder',
        items: [
          ...others.map((folder) => ({
            label: folder.name,
            icon: 'folder' as const,
            run: () => this.movedTo.emit(folder.id),
          })),
          {},
          newFolder,
        ],
      },
    ];
  }

  /** Leaving the field saves the name; Escape closed it before. */
  protected rename(title: string): void {
    if (!this.renaming()) {
      return;
    }
    this.renaming.set(false);
    if (title.trim() !== this.conversation().title) {
      this.renamed.emit(title);
    }
  }
}
