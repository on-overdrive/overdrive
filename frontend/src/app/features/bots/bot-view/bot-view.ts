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
import { ChatView } from '@features/chat/chat-view/chat-view';
import { AgentSandboxButton } from '@features/layout/agent-sandbox-button';
import { BotPortrait } from '../bot-portrait';
import { IconButton } from '@shared/icon-button/icon-button';
import { LoadingIndicator } from '@shared/loading-indicator/loading-indicator';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { BotConversationList } from '../bot-conversation-list/bot-conversation-list';
import { MOOD_LABELS } from '../bot-list/bot-list';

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
  templateUrl: './bot-view.html',
  styleUrl: './bot-view.css',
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
