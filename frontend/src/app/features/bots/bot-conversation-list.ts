import { NgTemplateOutlet } from '@angular/common';
import {
  Component,
  DestroyRef,
  computed,
  effect,
  inject,
  input,
  output,
  signal,
} from '@angular/core';
import type { Bot, Conversation } from '@backend/features/bots';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { faceOf } from '@shared/bot-avatar-parts';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { PromptStore } from '@core/dialogs/prompt-store';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ResizeHandle } from '@shared/resize-handle';
import { BotConversationItem } from './bot-conversation-item';
import { arrangeConversations, type ConversationSort } from './conversation-arrangement';
import { conversationDays } from './conversation-days';
import { ConversationFolderView } from './conversation-folder';
import { ConversationOrganizerStore } from './conversation-organizer-store';

const SEARCH_DELAY_MILLISECONDS = 250;
const SORT_LABELS: Record<ConversationSort, string> = {
  activity: 'Latest activity',
  created: 'Creation date',
  title: 'Title',
};

/** The conversations with a bot, by day, in its color. */
@Component({
  selector: 'app-bot-conversation-list',
  imports: [
    NgTemplateOutlet,
    BotConversationItem,
    ConversationFolderView,
    Icon,
    IconButton,
    ResizeHandle,
    TranslatePipe,
  ],
  host: {
    role: 'navigation',
    '[attr.aria-label]': "i18n.t('Conversations')",
    '[style.--bot-color]': 'color()',
  },
  template: `
    <button type="button" class="new" [disabled]="starting()" (click)="started.emit()">
      <span class="plus"><app-icon name="plus" [size]="12" /></span>
      {{ 'New conversation' | t }}
    </button>
    <div class="tools">
      <label class="search">
        <app-icon name="search" [size]="12" />
        <input
          type="search"
          spellcheck="false"
          [attr.aria-label]="'Search the conversations' | t"
          [placeholder]="'Search the conversations' | t"
          [value]="query()"
          (input)="query.set($any($event.target).value)"
        />
      </label>
      <app-icon-button
        icon="filter"
        [label]="'Sort: {sort}' | t: { sort: sortLabel() }"
        [size]="14"
        (pressed)="openSortMenu($event)"
      />
      <app-icon-button icon="folderPlus" label="New folder" [size]="14" (pressed)="newFolder()" />
    </div>
    <div class="days">
      @if (arranged().pinned.length > 0) {
        <section>
          <h2>{{ 'Pinned' | t }}</h2>
          @for (conversation of arranged().pinned; track conversation.terminalId) {
            <ng-container *ngTemplateOutlet="row; context: { $implicit: conversation }" />
          }
        </section>
      }
      @for (entry of arranged().folders; track entry.folder.id) {
        <app-conversation-folder
          [folder]="entry.folder"
          [collapsed]="organizer.isCollapsed(entry.folder.id)"
          [count]="entry.conversations.length"
          (toggled)="organizer.toggleCollapsed(entry.folder.id)"
          (renamed)="organizer.renameFolder(bot().id, entry.folder.id, $event)"
          (deleted)="deleteFolder(entry.folder.id)"
          (received)="move($event, entry.folder.id)"
          (folderDropped)="
            organizer.reorderFolder(bot().id, $event.folderId, entry.folder.id, $event.place)
          "
        >
          @for (conversation of entry.conversations; track conversation.terminalId) {
            <ng-container *ngTemplateOutlet="row; context: { $implicit: conversation }" />
          }
        </app-conversation-folder>
      }
      @for (day of days(); track day.label) {
        <section (dragover)="allowDropOut($event)" (drop)="dropOut($event)">
          @if (showDays()) {
            <h2>{{ day.label | t }}</h2>
          }
          @for (conversation of day.conversations; track conversation.terminalId) {
            <ng-container *ngTemplateOutlet="row; context: { $implicit: conversation }" />
          }
        </section>
      }
      @if (searching() && matched().size === 0 && !searchPending()) {
        <p class="empty">{{ 'No conversation matches' | t }}</p>
      }
    </div>
    <ng-template #row let-conversation>
      <app-bot-conversation-item
        [bot]="bot()"
        [conversation]="conversation"
        [status]="statuses.statusOf(conversation.terminalId)"
        [selected]="selectedTerminalId() === conversation.terminalId"
        [pinned]="conversation.pinned"
        [excerpt]="excerpts()[conversation.terminalId] ?? ''"
        [folders]="folders()"
        [folderId]="conversation.folderId"
        (picked)="picked.emit(conversation)"
        (renamed)="renamed.emit({ conversation, title: $event })"
        (removed)="removed.emit(conversation)"
        (pinToggled)="pin(conversation)"
        (movedTo)="move(conversation.terminalId, $event)"
        (newFolderAsked)="newFolder(conversation.terminalId)"
      />
    </ng-template>
    <app-resize-handle
      [label]="'Resize the list of conversations' | t"
      (moved)="resize($event)"
      (reset)="panels.resetBotConversations()"
    />
  `,
  styles: `
    :host {
      position: relative;
      display: flex;
      flex-direction: column;
      min-width: 0;
      min-height: 0;
      border-inline-end: 1px solid var(--color-border);
      background: color-mix(in srgb, var(--bot-color) 5%, var(--color-surface));
    }
    app-resize-handle {
      inset-inline-end: -5px;
    }
    .new {
      display: flex;
      flex: none;
      align-items: center;
      gap: var(--space-4);
      margin: var(--space-4) var(--space-4) var(--space-3);
      padding: var(--space-4);
      border: 1px solid color-mix(in srgb, var(--bot-color) 70%, var(--color-border));
      border-radius: var(--radius-lg);
      background: color-mix(in srgb, var(--bot-color) 22%, var(--color-surface));
      color: var(--color-text-strong);
      font: inherit;
      font-weight: 600;
      cursor: pointer;
    }
    .new:hover:not(:disabled) {
      background: color-mix(in srgb, var(--bot-color) 36%, var(--color-surface));
    }
    .new:disabled {
      opacity: 0.6;
      cursor: default;
    }
    .plus {
      display: grid;
      place-items: center;
      width: 22px;
      height: 22px;
      border-radius: 50%;
      background: var(--bot-color);
      color: #111418;
    }
    .tools {
      display: flex;
      flex: none;
      align-items: center;
      gap: var(--space-1);
      padding: 0 var(--space-4) var(--space-2);
    }
    .search {
      position: relative;
      display: flex;
      flex: 1;
      align-items: center;
      min-width: 0;
    }
    .search app-icon {
      position: absolute;
      inset-inline-start: var(--space-4);
      color: var(--color-text-subtle);
      pointer-events: none;
    }
    .search input {
      width: 100%;
      height: 28px;
      padding: 0 var(--space-4) 0 28px;
      border: 1px solid var(--color-border);
      border-radius: var(--radius-md);
      background: var(--color-field);
      color: var(--color-text-strong);
      font: inherit;
      font-size: var(--text-sm);
      outline: none;
    }
    .search input:focus {
      border-color: var(--color-accent);
    }
    .empty {
      margin: 0;
      padding: 0 var(--space-4);
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
    .days {
      display: flex;
      flex: 1;
      flex-direction: column;
      gap: var(--space-5);
      min-height: 0;
      padding: var(--space-3) var(--space-4) var(--space-5);
      overflow-y: auto;
    }
    section {
      display: flex;
      flex-direction: column;
      gap: var(--space-1);
    }
    h2 {
      margin: 0;
      padding: 0 var(--space-4) var(--space-1);
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
      font-weight: 600;
    }
  `,
})
export class BotConversationList {
  readonly bot = input.required<Bot>();
  readonly conversations = input.required<Conversation[]>();
  readonly selectedTerminalId = input('');
  readonly starting = input(false);
  readonly started = output<void>();
  readonly picked = output<Conversation>();
  readonly renamed = output<{ conversation: Conversation; title: string }>();
  readonly removed = output<Conversation>();
  /** The pins and folders of the conversations changed: read them again. */
  readonly changed = output<void>();

  protected readonly panels = inject(PanelsStore);
  protected readonly statuses = inject(AgentStatusesStore);
  protected readonly i18n = inject(I18nStore);
  protected readonly organizer = inject(ConversationOrganizerStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly prompts = inject(PromptStore);

  protected readonly query = signal('');
  protected readonly searching = computed(() => this.query().trim() !== '');
  /** The conversations the search found, with a text around each match. */
  protected readonly matched = signal<ReadonlySet<string>>(new Set());
  protected readonly excerpts = signal<Record<string, string>>({});
  protected readonly searchPending = signal(false);
  protected readonly folders = computed(() => this.organizer.foldersOf(this.bot().id));
  protected readonly arranged = computed(() =>
    arrangeConversations(this.conversations(), this.folders(), {
      sort: this.organizer.sort(),
      matches: this.searching() ? this.matched() : undefined,
    }),
  );
  protected readonly days = computed(() => conversationDays(this.arranged().others));
  /** Headings by day only mean something when the list goes by date. */
  protected readonly showDays = computed(() => this.organizer.sort() !== 'title');
  protected readonly sortLabel = computed(() => this.i18n.t(SORT_LABELS[this.organizer.sort()]));
  protected readonly color = computed(() => faceOf(this.bot().avatar, this.bot().name).color);

  constructor() {
    effect(() => void this.organizer.load(this.bot().id));
    // A search waits for a pause in the typing, then asks the backend, which reads the messages.
    effect((onCleanup) => {
      const query = this.query().trim();
      const botId = this.bot().id;
      if (!query) {
        this.matched.set(new Set());
        this.excerpts.set({});
        return;
      }
      this.searchPending.set(true);
      const timer = setTimeout(() => void this.search(botId, query), SEARCH_DELAY_MILLISECONDS);
      onCleanup(() => clearTimeout(timer));
    });
    inject(DestroyRef).onDestroy(() => this.organizer.dragging.set(undefined));
  }

  private async search(botId: string, query: string): Promise<void> {
    try {
      const matches = await this.organizer.search(botId, query);
      if (query === this.query().trim() && botId === this.bot().id) {
        this.matched.set(new Set(matches.map((match) => match.terminalId)));
        this.excerpts.set(
          Object.fromEntries(
            matches
              .filter((match) => match.inMessages)
              .map((match) => [match.terminalId, match.excerpt]),
          ),
        );
      }
    } catch {
      // The list shows no match until the next keystroke.
    } finally {
      this.searchPending.set(false);
    }
  }

  protected openSortMenu(event: MouseEvent): void {
    this.contextMenu.openBelow(
      event,
      (Object.keys(SORT_LABELS) as ConversationSort[]).map((sort) => ({
        label: this.i18n.t(SORT_LABELS[sort]),
        icon: this.organizer.sort() === sort ? 'check' : undefined,
        run: () => this.organizer.sort.set(sort),
      })),
    );
  }

  /** Asks a name, creates the folder, and moves a conversation into it when one is given. */
  protected async newFolder(terminalId?: string): Promise<void> {
    const name = await this.prompts.ask({
      title: this.i18n.t('New folder'),
      label: this.i18n.t('Name of the folder'),
      confirmLabel: this.i18n.t('Create'),
    });
    if (!name) {
      return;
    }
    const folderId = await this.organizer.createFolder(this.bot().id, name);
    if (folderId && terminalId) {
      await this.organizer.moveConversation(this.bot().id, terminalId, folderId);
    }
    this.changed.emit();
  }

  protected async deleteFolder(folderId: string): Promise<void> {
    await this.organizer.deleteFolder(this.bot().id, folderId);
    this.changed.emit();
  }

  protected async move(terminalId: string, folderId: string | undefined): Promise<void> {
    this.organizer.dragging.set(undefined);
    await this.organizer.moveConversation(this.bot().id, terminalId, folderId);
    this.changed.emit();
  }

  protected async pin(conversation: Conversation): Promise<void> {
    await this.organizer.pinConversation(
      this.bot().id,
      conversation.terminalId,
      !conversation.pinned,
    );
    this.changed.emit();
  }

  /** The days area takes a conversation back out of its folder. */
  protected allowDropOut(event: DragEvent): void {
    if (this.organizer.dragging()) {
      event.preventDefault();
    }
  }

  protected dropOut(event: DragEvent): void {
    const terminalId = this.organizer.dragging();
    if (terminalId) {
      event.preventDefault();
      void this.move(terminalId, undefined);
    }
  }

  /** The edge is on the left when the language reads from right to left. */
  protected resize(delta: number): void {
    const rightToLeft = document.documentElement.dir === 'rtl';
    this.panels.resizeBotConversations(rightToLeft ? -delta : delta);
  }
}
