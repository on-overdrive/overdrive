import { Component, computed, inject, input, output, signal } from '@angular/core';
import { TaskStatus } from '@backend/domain';
import type { Bot, Conversation } from '@backend/features/bots';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { moodOfStatus } from '@core/workspace/bots-store';
import { Autofocus } from '@shared/autofocus';
import { BotPortrait } from './bot-portrait';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { timeSince } from '@shared/time-since';
import { MOOD_LABELS } from './bot-list';
import { dayLabelOf } from './conversation-days';
import { ConversationOrganizerStore } from './conversation-organizer-store';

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
  template: `
    <app-bot-portrait [bot]="bot()" [mood]="mood()" [size]="30" aria-hidden="true" />
    @if (renaming()) {
      <input
        class="rename"
        autofocus
        [attr.aria-label]="'Name of the conversation' | t"
        [value]="conversation().title"
        (keydown.enter)="$any($event.target).blur()"
        (keydown.escape)="renaming.set(false)"
        (blur)="rename($any($event.target).value)"
      />
    } @else {
      <button
        type="button"
        class="pick"
        [attr.aria-current]="selected()"
        (click)="picked.emit()"
        (dblclick)="renaming.set(true)"
      >
        <span class="title" [title]="conversation().title">
          @if (pinned()) {
            <app-icon class="pinned" name="pin" [size]="11" />
          }
          {{ conversation().title || ('New conversation' | t) }}</span
        >
        @if (excerpt()) {
          <span class="excerpt">{{ excerpt() }}</span>
        }
        <span class="details">
          @if (state(); as label) {
            <span class="state" [class]="mood()">{{ label | t }}</span> ·
          }
          {{ when() }}
        </span>
      </button>
      <span class="actions">
        <app-icon-button
          [icon]="pinned() ? 'unpin' : 'pin'"
          [label]="pinned() ? 'Unpin the conversation' : 'Pin the conversation'"
          [size]="12"
          (pressed)="pinToggled.emit()"
        />
        <app-icon-button
          icon="edit"
          label="Rename the conversation"
          [size]="12"
          (pressed)="renaming.set(true)"
        />
        <app-icon-button
          icon="trash"
          label="Delete the conversation"
          [size]="12"
          (pressed)="removed.emit()"
        />
      </span>
    }
  `,
  styles: `
    :host {
      position: relative;
      display: flex;
      align-items: center;
      gap: var(--space-4);
      padding: var(--space-3) var(--space-4);
      border-radius: var(--radius-lg);
    }
    :host(:hover) {
      background: var(--color-hover);
    }
    :host(.selected) {
      background: color-mix(in srgb, var(--bot-color) 24%, transparent);
      box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--bot-color) 60%, transparent);
    }
    :host(.ended:not(.selected, :hover)) app-bot-portrait {
      opacity: 0.6;
    }
    .pick {
      display: flex;
      flex: 1;
      flex-direction: column;
      gap: var(--space-1);
      min-width: 0;
      padding: 0;
      border: none;
      background: none;
      color: var(--color-text);
      text-align: start;
      cursor: pointer;
      outline: none;
    }
    /* The whole row picks the conversation, its face included. */
    .pick::before {
      position: absolute;
      inset: 0;
      border-radius: var(--radius-lg);
      content: '';
    }
    .pick:focus-visible::before {
      outline: 2px solid var(--color-accent);
      outline-offset: -2px;
    }
    .title,
    .details {
      overflow: hidden;
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .title {
      color: var(--color-text-strong);
      font-size: var(--text-base);
    }
    :host(.selected) .title {
      font-weight: 600;
    }
    .pinned {
      margin-inline-end: var(--space-2);
      color: var(--color-accent);
    }
    .excerpt {
      overflow: hidden;
      color: var(--color-text-muted);
      font-size: var(--text-xs);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    :host(.dragged) {
      opacity: 0.4;
    }
    .details {
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
    :host(.selected) .details {
      color: var(--color-text);
    }
    .state {
      color: var(--color-text-muted);
      font-weight: 600;
    }
    .state.idle {
      color: var(--color-success);
    }
    .state.working {
      color: var(--color-info);
    }
    .state.waiting {
      color: var(--color-warning);
    }
    .state.error {
      color: var(--color-danger);
    }
    /* Over the end of the row, so that the title has its whole width until then. */
    .actions {
      position: absolute;
      inset-inline-end: var(--space-3);
      display: flex;
      border-radius: var(--radius-md);
      background: var(--color-surface-raised);
      box-shadow: 0 0 0 1px var(--color-border);
      opacity: 0;
    }
    :host(:hover) .actions,
    .actions:focus-within {
      opacity: 1;
    }
    .rename {
      flex: 1;
      min-width: 0;
      padding: var(--space-2) var(--space-3);
      border: 1px solid var(--color-accent);
      border-radius: var(--radius-sm);
      background: var(--color-background);
      color: var(--color-text-strong);
      font: inherit;
      outline: none;
    }
  `,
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
  protected readonly when = computed(() => {
    const startedAt = this.conversation().startedAt;
    const language = this.i18n.language();
    // Its group already says "Yesterday": the time tells more.
    return dayLabelOf(startedAt) === 'Yesterday'
      ? new Date(startedAt).toLocaleTimeString(language, { hour: 'numeric', minute: '2-digit' })
      : timeSince(startedAt, language);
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
      ...this.folders()
        .filter((folder) => folder.id !== this.folderId())
        .map((folder) => ({
          label: t('Move to {name}', { name: folder.name }),
          icon: 'folder' as const,
          run: () => this.movedTo.emit(folder.id),
        })),
      {
        label: t('Move to a new folder…'),
        icon: 'folderPlus',
        run: () => this.newFolderAsked.emit(),
      },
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
