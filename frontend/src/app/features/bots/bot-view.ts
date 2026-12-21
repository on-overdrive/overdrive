import { Component, DestroyRef, computed, effect, inject, signal, untracked } from '@angular/core';
import type { AgentStatusChangedEvent } from '@backend/domain';
import type { Bot, Conversation } from '@backend/features/bots';
import { ConfirmationStore } from '@core/dialogs/confirmation-store';
import { ToastStore } from '@core/notifications/toast-store';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { BotsStore } from '@core/workspace/bots-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { ChatView } from '@features/chat/chat-view';
import { AgentSandboxButton } from '@features/layout/agent-sandbox-button';
import { BotPortrait } from './bot-portrait';
import { IconButton } from '@shared/icon-button';
import { LoadingIndicator } from '@shared/loading-indicator';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { BotConversationList } from './bot-conversation-list';
import { MOOD_LABELS } from './bot-list';

/** How often the conversations are read again while the bot shows. */
const REFRESH_MILLISECONDS = 4000;

/**
 * A bot on screen: its face and name, its conversations on the left, the
 * chosen one in the middle as a chat, and what it did on the right.
 */
@Component({
  selector: 'app-bot-view',
  imports: [
    TranslatePipe,
    BotPortrait,
    BotConversationList,
    ChatView,
    AgentSandboxButton,
    IconButton,
    LoadingIndicator,
  ],
  template: `
    @if (bot(); as bot) {
      <header>
        <app-bot-portrait [bot]="bot" [mood]="store.moodOf(bot)" [size]="28" />
        <div class="identity">
          <h1>{{ bot.name }}</h1>
          <span class="details">
            {{ moodLabel(bot) | t }} · {{ agents.displayName(bot.providerIdentifier) }}
          </span>
        </div>
        <span class="spacer"></span>
        @if (selected(); as conversation) {
          <app-agent-sandbox-button
            [taskId]="bot.taskId"
            [terminalId]="conversation.terminalId"
            [provider]="bot.providerIdentifier"
            [running]="conversation.running"
          />
        }
        <app-icon-button
          icon="settings"
          label="Bot settings"
          (pressed)="selection.botIdForEditing.set(bot.id)"
        />
      </header>
      <div class="body" [style.--conversations-width.px]="panels.botConversationsWidth()">
        <app-bot-conversation-list
          [bot]="bot"
          [conversations]="conversations()"
          [selectedTerminalId]="selectedTerminalId()"
          [starting]="starting()"
          (started)="start(bot, '')"
          (picked)="selectedTerminalId.set($event.terminalId)"
          (renamed)="rename(bot, $event.conversation, $event.title)"
          (removed)="remove(bot, $event)"
          (changed)="load(bot.id)"
        />
        <section class="conversation-pane">
          @if (selected(); as conversation) {
            @for (terminalId of [conversation.terminalId]; track terminalId) {
              <app-chat-view
                [taskId]="bot.taskId"
                [terminalId]="terminalId"
                [running]="conversation.running"
                [resume]="resume"
                [provider]="bot.providerIdentifier"
                [worktreePath]="bot.folder"
                [simple]="true"
                [alone]="true"
                [speakerName]="bot.name"
              />
            }
          } @else if (loading()) {
            <app-loading-indicator />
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
      /* At most half of a narrow window, so the chat stays readable. */
      grid-template-columns: min(var(--conversations-width), 50%) minmax(0, 1fr);
      min-height: 0;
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
  protected readonly panels = inject(PanelsStore);
  private readonly statuses = inject(AgentStatusesStore);
  protected readonly i18n = inject(I18nStore);
  private readonly toasts = inject(ToastStore);
  private readonly confirmations = inject(ConfirmationStore);

  protected readonly bot = computed(() => this.store.find(this.selection.botId()));
  private readonly taskId = computed(() => this.bot()?.taskId ?? '');
  protected readonly conversations = signal<Conversation[]>([]);
  protected readonly selectedTerminalId = signal('');
  protected readonly selected = computed(() =>
    this.conversations().find(
      (conversation) => conversation.terminalId === this.selectedTerminalId(),
    ),
  );
  protected readonly draft = signal('');
  protected readonly starting = signal(false);
  /** The conversations of the bot shown are read for the first time. */
  protected readonly loading = signal(false);

  constructor() {
    // Another bot shows: its own conversations, its latest open one first,
    // at once when they were read before, else once they are.
    effect(() => {
      const botId = this.selection.botId();
      untracked(() => {
        this.selectedTerminalId.set('');
        this.draft.set('');
        const known = this.store.knownConversationsOf(botId);
        this.show(known ?? []);
        this.loading.set(known === undefined);
        void this.load(botId);
      });
    });
    // A finished conversation keeps its check while the bot is on screen, as
    // a task does, and is cleared once the user moves on.
    effect((onCleanup) => {
      const taskId = this.taskId();
      if (taskId) {
        void this.statuses.load(taskId);
        onCleanup(() => this.store.markSeen(taskId));
      }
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

  /** Runs the agent of the shown conversation again, which goes on with the message. */
  protected readonly resume = async (message: string): Promise<void> => {
    const [bot, conversation] = [this.bot(), this.selected()];
    if (!bot || !conversation) {
      return;
    }
    try {
      await this.store.resumeConversation(bot.id, conversation.sessionId, message);
    } finally {
      await this.load(bot.id);
    }
  };

  /** Names a conversation; an empty name gives it back its first message. */
  protected async rename(bot: Bot, conversation: Conversation, title: string): Promise<void> {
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

  protected async load(botId: string): Promise<void> {
    if (!botId) {
      return;
    }
    try {
      const conversations = await this.store.conversations(botId);
      if (botId === this.selection.botId()) {
        this.show(conversations);
      }
    } catch {
      // The list shows again at the next refresh.
    } finally {
      if (botId === this.selection.botId()) {
        this.loading.set(false);
      }
    }
  }

  private show(conversations: Conversation[]): void {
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
  }
}
