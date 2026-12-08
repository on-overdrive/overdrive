import {
  Component,
  DestroyRef,
  ElementRef,
  computed,
  effect,
  inject,
  input,
  output,
  signal,
  untracked,
  viewChild,
} from '@angular/core';
import { TaskStatus } from '@backend/domain';
import { Service as ConversationsService, type Message } from '@backend/features/conversations';
import { ToastStore } from '@core/notifications/toast-store';
import { readFailure } from '@core/runtime/failure';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ChatComposer } from './chat-composer';
import { ChatMessage } from './chat-message';
import { ChatSubagents } from './chat-subagents';

/** How often the transcript is checked while the agent works, and while it rests. */
const WORKING_POLL_MILLISECONDS = 700;
const RESTING_POLL_MILLISECONDS = 2500;
/** How close to the bottom the list counts as following the latest message. */
const FOLLOW_MARGIN_PIXELS = 80;

/**
 * The experimental chat of an agent: its transcript drawn as messages, and
 * a field whose messages are typed into the agent's terminal.
 */
@Component({
  selector: 'app-chat-view',
  imports: [Icon, TranslatePipe, ChatComposer, ChatMessage, ChatSubagents],
  template: `
    <div class="messages" #list (scroll)="trackScroll()">
      @if (truncated()) {
        <p class="note">{{ 'Older messages are in the terminal.' | t }}</p>
      }
      @for (message of messages(); track message.id + $index) {
        <app-chat-message [message]="message" [taskId]="taskId()" [terminalId]="terminalId()" />
      } @empty {
        <p class="note empty">
          {{ (loaded() ? 'Write to the agent below to start.' : 'Reading the conversation…') | t }}
        </p>
      }
      @if (failure()) {
        <p class="note failure">{{ failure() }}</p>
      }
      @if (working()) {
        <p class="working"><span class="dot"></span>{{ 'The agent is working…' | t }}</p>
      }
    </div>
    @if (waiting()) {
      <div class="waiting">
        <app-icon name="question" [size]="14" />
        <span>{{ 'The agent is asking you something in its terminal.' | t }}</span>
        <button type="button" class="button small primary" (click)="terminalRequested.emit()">
          {{ 'Answer in the terminal' | t }}
        </button>
      </div>
    }
    <div class="dock">
      @if (hasSubagents()) {
        <app-chat-subagents [messages]="messages()" />
      }
    </div>
    <app-chat-composer
      [taskId]="taskId()"
      [terminalId]="terminalId()"
      [provider]="provider()"
      [agentName]="agentName()"
      [worktreePath]="worktreePath()"
      [working]="working()"
      [disabled]="!running()"
      [placeholder]="
        running()
          ? 'Message the agent, tag @files, or use /commands'
          : 'Start the agent to write to it'
      "
      (sent)="send($event)"
      (stopped)="interrupt()"
    />
  `,
  styles: `
    :host {
      display: flex;
      flex-direction: column;
      background: var(--color-background);
    }
    .messages {
      display: flex;
      flex: 1;
      flex-direction: column;
      gap: var(--space-6);
      min-height: 0;
      padding: var(--space-7) max(var(--space-6), calc((100% - 760px) / 2));
      overflow-y: auto;
    }
    .note {
      margin: 0;
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
      text-align: center;
    }
    .empty {
      margin: auto 0;
    }
    .failure {
      color: var(--color-danger);
    }
    .working {
      display: flex;
      align-items: center;
      gap: var(--space-3);
      margin: 0;
      color: var(--color-text-subtle);
      font-size: var(--text-sm);
    }
    .dot {
      width: 8px;
      height: 8px;
      border-radius: 50%;
      background: var(--color-info);
      animation: pulse 1.2s ease-in-out infinite;
    }
    @keyframes pulse {
      50% {
        opacity: 0.3;
      }
    }
    .waiting {
      display: flex;
      align-items: center;
      gap: var(--space-4);
      padding: var(--space-4) var(--space-6);
      border-top: 1px solid var(--color-border);
      background: color-mix(in srgb, var(--color-status-waiting) 12%, transparent);
      color: var(--color-text-strong);
      font-size: var(--text-sm);
    }
    .waiting span {
      flex: 1;
    }
    .dock {
      display: flex;
      padding: var(--space-3) max(var(--space-6), calc((100% - 760px) / 2));
    }
    .dock:empty {
      padding-bottom: 0;
    }
  `,
})
export class ChatView {
  readonly taskId = input.required<string>();
  readonly terminalId = input.required<string>();
  readonly running = input(false);
  readonly provider = input('');
  readonly worktreePath = input('');
  /** Asks to show the terminal, where the agent waits for an answer. */
  readonly terminalRequested = output();
  /** Tells that this agent's transcript cannot be read as a chat. */
  readonly unsupported = output();

  private readonly statuses = inject(AgentStatusesStore);
  private readonly agents = inject(AgentsStore);
  protected readonly agentName = computed(() => this.agents.displayName(this.provider()));
  protected readonly hasSubagents = computed(() =>
    this.messages().some((message) => (message.parts ?? []).some((part) => !!part.tool?.subagent)),
  );
  private readonly toasts = inject(ToastStore);
  private readonly list = viewChild.required<ElementRef<HTMLElement>>('list');

  protected readonly messages = signal<Message[]>([]);
  protected readonly truncated = signal(false);
  protected readonly loaded = signal(false);
  protected readonly failure = signal('');
  private readonly status = computed(() => this.statuses.statusOf(this.terminalId()));
  protected readonly working = computed(
    () => this.running() && this.status() === TaskStatus.TaskStatusRunning,
  );
  protected readonly waiting = computed(
    () => this.running() && this.status() === TaskStatus.TaskStatusWaitingForInput,
  );
  private revision = '';
  private following = true;
  private timer: ReturnType<typeof setTimeout> | undefined;

  constructor() {
    effect(() => {
      void this.statuses.load(this.taskId());
      this.terminalId();
      untracked(() => {
        this.revision = '';
        this.following = true;
        void this.poll();
      });
    });
    inject(DestroyRef).onDestroy(() => clearTimeout(this.timer));
  }

  protected trackScroll(): void {
    const list = this.list().nativeElement;
    this.following = list.scrollHeight - list.scrollTop - list.clientHeight < FOLLOW_MARGIN_PIXELS;
  }

  protected async send(text: string): Promise<void> {
    this.following = true;
    try {
      await ConversationsService.Send(this.taskId(), this.terminalId(), text);
      this.schedule(0);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected async interrupt(): Promise<void> {
    try {
      await ConversationsService.Interrupt(this.taskId(), this.terminalId());
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  private async poll(): Promise<void> {
    clearTimeout(this.timer);
    if (!inDesktopHost()) {
      return;
    }
    const terminalId = this.terminalId();
    try {
      const conversation = await ConversationsService.Conversation(
        this.taskId(),
        terminalId,
        this.revision,
      );
      if (terminalId !== this.terminalId()) {
        return;
      }
      this.failure.set('');
      if (!conversation.supported) {
        this.unsupported.emit();
        return;
      }
      if (conversation.changed) {
        this.revision = conversation.revision;
        this.messages.set(conversation.messages ?? []);
        this.truncated.set(conversation.truncated);
        this.scrollToEndIfFollowing();
      }
      this.loaded.set(true);
    } catch (error) {
      this.failure.set(readFailure(error).message);
    }
    this.schedule(this.working() ? WORKING_POLL_MILLISECONDS : RESTING_POLL_MILLISECONDS);
  }

  private schedule(delay: number): void {
    clearTimeout(this.timer);
    this.timer = setTimeout(() => void this.poll(), delay);
  }

  private scrollToEndIfFollowing(): void {
    if (!this.following) {
      return;
    }
    requestAnimationFrame(() => {
      const list = this.list().nativeElement;
      list.scrollTop = list.scrollHeight;
    });
  }
}
