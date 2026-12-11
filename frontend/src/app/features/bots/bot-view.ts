import { Component, DestroyRef, computed, effect, inject, signal, untracked } from '@angular/core';
import type { AgentStatusChangedEvent } from '@backend/domain';
import type { Bot, Conversation } from '@backend/features/bots';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { AgentsStore } from '@core/workspace/agents-store';
import { BotsStore } from '@core/workspace/bots-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { ChatView } from '@features/chat/chat-view';
import { BotAvatar } from '@shared/bot-avatar';
import { Autofocus } from '@shared/autofocus';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { timeSince } from '@shared/time-since';
import { BotActivity } from './bot-activity';
import { BotReactions } from './bot-reactions';
import { MOOD_LABELS } from './bot-list';

/** How often the conversations are read again while the bot shows. */
const REFRESH_MILLISECONDS = 4000;

/** Remembers whether the reactions and the activity of the bots show. */
const SIDE_STORAGE_KEY = 'overdrive.bot-side';

/**
 * A bot on screen: its face and name, its conversations on the left, the
 * chosen one in the middle as a chat, and what it did on the right.
 */
@Component({
  selector: 'app-bot-view',
  imports: [
    TranslatePipe,
    Autofocus,
    BotAvatar,
    ChatView,
    BotActivity,
    BotReactions,
    Icon,
    IconButton,
  ],
  template: `
    @if (bot(); as bot) {
      <header>
        <app-bot-avatar
          [avatar]="bot.avatar"
          [name]="bot.name"
          [mood]="store.moodOf(bot)"
          [size]="28"
        />
        <div class="identity">
          <h1>{{ bot.name }}</h1>
          <span class="details">
            {{ moodLabel(bot) | t }} · {{ agents.displayName(bot.providerIdentifier) }}
          </span>
        </div>
        <span class="spacer"></span>
        <app-icon-button
          icon="sidebar"
          [label]="sideOpen() ? 'Hide the activity' : 'Show the activity'"
          [active]="sideOpen()"
          (pressed)="toggleSide()"
        />
        <app-icon-button
          icon="edit"
          label="Edit the bot"
          (pressed)="selection.botIdForEditing.set(bot.id)"
        />
      </header>
      <div class="body">
        <nav class="conversations" [attr.aria-label]="'Conversations' | t">
          <button
            type="button"
            class="button small new"
            [disabled]="starting()"
            (click)="start(bot, '')"
          >
            <app-icon name="plus" [size]="12" />{{ 'New conversation' | t }}
          </button>
          @for (conversation of conversations(); track conversation.sessionId) {
            <div
              class="conversation"
              [class.selected]="selectedTerminalId() === conversation.terminalId"
            >
              @if (renaming() === conversation.terminalId) {
                <input
                  class="rename"
                  autofocus
                  [attr.aria-label]="'Name of the conversation' | t"
                  [value]="conversation.title"
                  (keydown.enter)="$any($event.target).blur()"
                  (keydown.escape)="renaming.set('')"
                  (blur)="rename(bot, conversation, $any($event.target).value)"
                />
              } @else {
                <button
                  type="button"
                  class="pick"
                  (click)="selectedTerminalId.set(conversation.terminalId)"
                  (dblclick)="renaming.set(conversation.terminalId)"
                >
                  <span class="state" [class.running]="conversation.running"></span>
                  <span class="title" [title]="conversation.title">{{
                    conversation.title || ('New conversation' | t)
                  }}</span>
                  <span class="when">{{ when(conversation) }}</span>
                </button>
                <app-icon-button
                  class="action"
                  icon="edit"
                  label="Rename the conversation"
                  [size]="12"
                  (pressed)="renaming.set(conversation.terminalId)"
                />
              }
              <app-icon-button
                class="action"
                icon="trash"
                label="Delete the conversation"
                [size]="12"
                (pressed)="remove(bot, conversation)"
              />
            </div>
          }
        </nav>
        <section class="conversation-pane">
          @if (selected(); as conversation) {
            @if (!conversation.running) {
              <div class="ended">
                <span>{{ 'This conversation ended.' | t }}</span>
                <button
                  type="button"
                  class="button small primary"
                  [disabled]="starting()"
                  (click)="resume(bot, conversation)"
                >
                  <app-icon name="resume" [size]="12" />{{ 'Resume it' | t }}
                </button>
              </div>
            }
            @for (terminalId of [conversation.terminalId]; track terminalId) {
              <app-chat-view
                [taskId]="bot.taskId"
                [terminalId]="terminalId"
                [running]="conversation.running"
                [provider]="bot.providerIdentifier"
                [worktreePath]="bot.folder"
                [simple]="true"
                [speakerName]="bot.name"
              />
            }
          } @else {
            <form class="start" (submit)="$event.preventDefault(); start(bot, draft())">
              <textarea
                class="composer"
                rows="2"
                [placeholder]="i18n.t('Message {name}', { name: bot.name })"
                [value]="draft()"
                (input)="draft.set($any($event.target).value)"
                (keydown.enter)="sendOnEnter($event, bot)"
              ></textarea>
              <app-icon-button
                icon="push"
                label="Send"
                [disabled]="starting() || !draft().trim()"
                (pressed)="start(bot, draft())"
              />
            </form>
          }
        </section>
        @if (sideOpen()) {
          <aside class="side">
            <app-bot-reactions [botId]="bot.id" />
            <app-bot-activity class="activity" [botId]="bot.id" />
          </aside>
        }
      </div>
    }
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      min-height: 0;
      margin: 0 var(--space-3) var(--space-3);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-lg);
      background: var(--color-surface);
      overflow: hidden;
    }
    header {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      padding: var(--space-2) var(--space-3) var(--space-2) var(--space-5);
      border-bottom: 1px solid var(--color-border);
    }
    .identity {
      display: flex;
      align-items: baseline;
      gap: var(--space-3);
      min-width: 0;
      white-space: nowrap;
    }
    h1 {
      margin: 0;
      color: var(--color-text-strong);
      font-size: var(--text-md);
    }
    .details {
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
    .spacer {
      flex: 1;
    }
    .body {
      display: grid;
      flex: 1;
      grid-template-columns: 220px minmax(0, 1fr) auto;
      min-height: 0;
    }
    .conversations {
      display: flex;
      flex-direction: column;
      gap: var(--space-1);
      padding: var(--space-4) var(--space-3);
      border-right: 1px solid var(--color-border);
      overflow-y: auto;
    }
    .new {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      gap: var(--space-2);
      margin-bottom: var(--space-4);
    }
    .conversation {
      display: flex;
      align-items: center;
      border-radius: var(--radius-md);
    }
    .pick {
      display: flex;
      flex: 1;
      align-items: center;
      gap: var(--space-3);
      min-width: 0;
      padding: var(--space-3) var(--space-4);
      border: none;
      background: none;
      color: var(--color-text);
      font-size: var(--text-sm);
      text-align: left;
      cursor: pointer;
    }
    .action {
      opacity: 0;
    }
    .action:last-child {
      margin-right: var(--space-2);
    }
    .conversation:hover .action,
    .action:focus-within {
      opacity: 1;
    }
    .conversation:hover .when {
      display: none;
    }
    .rename {
      flex: 1;
      min-width: 0;
      margin: var(--space-1) var(--space-2);
      padding: var(--space-2) var(--space-3);
      border: 1px solid var(--color-accent);
      border-radius: var(--radius-sm);
      background: var(--color-background);
      color: var(--color-text-strong);
      font: inherit;
      font-size: var(--text-sm);
      outline: none;
    }
    .side {
      display: flex;
      flex-direction: column;
      width: 248px;
      min-height: 0;
      border-left: 1px solid var(--color-border);
    }
    .activity {
      flex: 1;
    }
    .conversation:hover {
      background: var(--color-hover);
    }
    .conversation.selected {
      background: var(--color-selection);
    }
    .state {
      flex: none;
      width: 8px;
      height: 8px;
      border-radius: 50%;
      background: var(--color-border-strong);
    }
    .state.running {
      background: var(--color-status-running);
    }
    .title {
      flex: 1;
      min-width: 0;
      overflow: hidden;
      color: var(--color-text-strong);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .when {
      flex: none;
      color: var(--color-text-subtle);
      font-size: var(--text-xs);
    }
    .conversation-pane {
      display: flex;
      flex-direction: column;
      min-width: 0;
      min-height: 0;
    }
    .conversation-pane > app-chat-view {
      flex: 1;
      min-height: 0;
    }
    .ended {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      padding: var(--space-3) var(--space-6);
      border-bottom: 1px solid var(--color-border);
      color: var(--color-text-muted);
      font-size: var(--text-sm);
    }
    .ended .button,
    .new {
      display: inline-flex;
      align-items: center;
      gap: var(--space-2);
    }
    .start {
      display: flex;
      align-items: flex-end;
      gap: var(--space-3);
      margin: auto var(--space-6) var(--space-6);
      padding: var(--space-4);
      border: 1px solid var(--color-border);
      border-radius: var(--radius-lg);
      background: var(--color-surface);
    }
    .composer {
      flex: 1;
      border: none;
      background: none;
      color: var(--color-text);
      font: inherit;
      resize: none;
      outline: none;
    }
  `,
})
export class BotView {
  protected readonly store = inject(BotsStore);
  protected readonly selection = inject(SelectionStore);
  protected readonly agents = inject(AgentsStore);
  protected readonly i18n = inject(I18nStore);
  private readonly toasts = inject(ToastStore);
  private readonly confirmations = inject(ConfirmationStore);
  protected readonly sideOpen = signal(localStorage.getItem(SIDE_STORAGE_KEY) !== 'false');

  protected readonly bot = computed(() => this.store.find(this.selection.botId()));
  protected readonly conversations = signal<Conversation[]>([]);
  protected readonly selectedTerminalId = signal('');
  protected readonly selected = computed(() =>
    this.conversations().find(
      (conversation) => conversation.terminalId === this.selectedTerminalId(),
    ),
  );
  protected readonly draft = signal('');
  protected readonly starting = signal(false);

  constructor() {
    // Another bot shows: its own conversations, its latest open one first.
    effect(() => {
      const botId = this.selection.botId();
      untracked(() => {
        this.conversations.set([]);
        this.selectedTerminalId.set('');
        this.draft.set('');
        void this.load(botId);
      });
    });
    const timer = setInterval(() => void this.load(this.selection.botId()), REFRESH_MILLISECONDS);
    const stopListening = onRuntimeEvent<AgentStatusChangedEvent>(
      'agent:status-changed',
      (event) => {
        if (event.taskId === this.bot()?.taskId) {
          void this.load(this.selection.botId());
        }
      },
    );
    inject(DestroyRef).onDestroy(() => {
      clearInterval(timer);
      stopListening();
    });
  }

  protected moodLabel(bot: Bot): string {
    return MOOD_LABELS[this.store.moodOf(bot)];
  }

  protected when(conversation: Conversation): string {
    return timeSince(conversation.startedAt, this.i18n.language());
  }

  protected async start(bot: Bot, prompt: string): Promise<void> {
    this.starting.set(true);
    try {
      const terminalId = await this.store.startConversation(bot.id, prompt);
      this.draft.set('');
      await this.load(bot.id);
      this.selectedTerminalId.set(terminalId);
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.starting.set(false);
    }
  }

  protected async resume(bot: Bot, conversation: Conversation): Promise<void> {
    this.starting.set(true);
    try {
      const terminalId = await this.store.resumeConversation(bot.id, conversation.sessionId);
      await this.load(bot.id);
      this.selectedTerminalId.set(terminalId);
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.starting.set(false);
    }
  }

  protected toggleSide(): void {
    this.sideOpen.update((open) => !open);
    localStorage.setItem(SIDE_STORAGE_KEY, String(this.sideOpen()));
  }

  protected readonly renaming = signal('');

  /** Names a conversation; an empty name gives it back its first message. */
  protected async rename(bot: Bot, conversation: Conversation, title: string): Promise<void> {
    if (this.renaming() !== conversation.terminalId) {
      return;
    }
    this.renaming.set('');
    if (title.trim() === conversation.title) {
      return;
    }
    try {
      await this.store.renameConversation(bot.id, conversation.terminalId, title);
      await this.load(bot.id);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /** Deletes a conversation, with the scheduled tasks the bot made in it, once confirmed. */
  protected async remove(bot: Bot, conversation: Conversation): Promise<void> {
    const confirmed = await this.confirmations.ask({
      title: this.i18n.t('Delete this conversation?'),
      message: this.i18n.t(
        'Its agent stops, and the scheduled tasks the bot created in it go away too. Its other actions stay.',
      ),
      confirmLabel: 'Delete',
      tone: 'danger',
    });
    if (!confirmed) {
      return;
    }
    try {
      await this.store.deleteConversation(bot.id, conversation.terminalId);
      if (this.selectedTerminalId() === conversation.terminalId) {
        this.selectedTerminalId.set('');
      }
      await this.load(bot.id);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /** Enter sends the first message; Shift and Enter goes to the line. */
  protected sendOnEnter(event: Event, bot: Bot): void {
    if ((event as KeyboardEvent).shiftKey || (event as KeyboardEvent).isComposing) {
      return;
    }
    event.preventDefault();
    if (this.draft().trim() && !this.starting()) {
      void this.start(bot, this.draft());
    }
  }

  private async load(botId: string): Promise<void> {
    if (!botId) {
      return;
    }
    try {
      const conversations = await this.store.conversations(botId);
      if (botId !== this.selection.botId()) {
        return;
      }
      // A resumed conversation runs again in its own terminal: one entry each.
      const seen = new Set<string>();
      const unique = conversations.filter((conversation) => {
        const fresh = !seen.has(conversation.terminalId);
        seen.add(conversation.terminalId);
        return fresh;
      });
      this.conversations.set(unique);
      // A conversation always shows: the open one, else the latest.
      const selected = this.selectedTerminalId();
      if (!unique.some((conversation) => conversation.terminalId === selected)) {
        const latest = unique.find((conversation) => conversation.running) ?? unique[0];
        this.selectedTerminalId.set(latest?.terminalId ?? '');
      }
    } catch {
      // The list shows again at the next refresh.
    }
  }
}
