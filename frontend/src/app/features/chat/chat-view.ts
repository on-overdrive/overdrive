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
import {
  Service as ConversationsService,
  type Answer,
  type Message,
  type Request as AgentRequest,
} from '@backend/features/conversations';
import { ToastStore } from '@core/notifications/toast-store';
import { readFailure } from '@core/runtime/failure';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { Icon } from '@shared/icon';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ChatComposer } from './chat-composer';
import { ChatPreferenceStore } from './chat-preference-store';
import { ChatMessage } from './chat-message';
import { ChatRequest } from './chat-request';
import { ChatSubagents } from './chat-subagents';

/** How often the transcript is checked while the agent works, and while it rests. */
const WORKING_POLL_MILLISECONDS = 700;
const RESTING_POLL_MILLISECONDS = 2500;
/** How often the chat tells it still shows the agent, under the 45 s the backend waits. */
const ATTACH_INTERVAL_MILLISECONDS = 15_000;
/** How close to the bottom the list counts as following the latest message. */
const FOLLOW_MARGIN_PIXELS = 80;

/**
 * The experimental chat of an agent: its transcript drawn as messages, and
 * a field whose messages are typed into the agent's terminal.
 */
@Component({
  selector: 'app-chat-view',
  imports: [Icon, TranslatePipe, ChatComposer, ChatMessage, ChatRequest, ChatSubagents],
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
    @if (requests().length > 0) {
      <div class="requests">
        @for (request of requests(); track request.id) {
          <app-chat-request
            [request]="request"
            (answered)="answer(request, $event)"
            (released)="release(request)"
          />
        }
      </div>
    } @else if (waiting()) {
      <div class="waiting">
        <app-icon name="question" [size]="14" />
        <span>{{ 'The agent is asking you something in its terminal.' | t }}</span>
        <button type="button" class="button small primary" (click)="terminalRequested.emit()">
          {{ 'Answer in the terminal' | t }}
        </button>
      </div>
    }
    <div class="dock">
      @if (subagentsRunning()) {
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
      (terminalNeeded)="terminalRequested.emit()"
    >
      <!-- Tools of the page around, such as the context meter, for the toolbar. -->
      <ng-container ngProjectAs="[chatComposerTool]">
        <ng-content select="[chatComposerTool]" />
      </ng-container>
    </app-chat-composer>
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
    .requests {
      display: flex;
      flex-direction: column;
      gap: var(--space-4);
      max-height: 60%;
      padding: var(--space-4) max(var(--space-6), calc((100% - 760px) / 2)) 0;
      overflow-y: auto;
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
  /**
   * Subagents show while one works; a call cut short by a stopped agent never
   * ends in the transcript, so the agent must be at work too.
   */
  protected readonly subagentsRunning = computed(
    () =>
      (this.working() || this.waiting()) &&
      this.messages().some((message) =>
        (message.parts ?? []).some((part) => !!part.tool?.subagent && !part.tool.done),
      ),
  );
  private readonly toasts = inject(ToastStore);
  private readonly list = viewChild.required<ElementRef<HTMLElement>>('list');

  protected readonly messages = signal<Message[]>([]);
  /** The questions and permission requests the agent waits on. */
  protected readonly requests = signal<AgentRequest[]>([]);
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
    const preferences = inject(ChatPreferenceStore);
    effect((onCleanup) => {
      const terminalId = this.terminalId();
      untracked(() => preferences.setShowsChat(terminalId, true));
      onCleanup(() => preferences.setShowsChat(terminalId, false));
    });
    effect(() => {
      void this.statuses.load(this.taskId());
      this.terminalId();
      untracked(() => {
        this.revision = '';
        this.following = true;
        void this.poll();
      });
    });
    // While the chat shows the agent, its questions wait for an answer here;
    // the chat says so again before the backend forgets it.
    effect((onCleanup) => {
      const [taskId, terminalId] = [this.taskId(), this.terminalId()];
      if (!inDesktopHost()) {
        return;
      }
      const attach = (): void => {
        void ConversationsService.AttachChat(taskId, terminalId).catch(() => undefined);
      };
      attach();
      void this.loadRequests();
      const heartbeat = setInterval(attach, ATTACH_INTERVAL_MILLISECONDS);
      const stopListening = onRuntimeEvent<{ terminalId: string }>(
        'conversation:requests-changed',
        (event) => {
          if (event.terminalId === terminalId) {
            void this.loadRequests();
          }
        },
      );
      onCleanup(() => {
        clearInterval(heartbeat);
        stopListening();
        void ConversationsService.DetachChat(taskId, terminalId).catch(() => undefined);
        this.requests.set([]);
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

  protected async answer(request: AgentRequest, answer: Answer): Promise<void> {
    try {
      await ConversationsService.AnswerRequest(request.id, answer);
      this.following = true;
    } catch (error) {
      this.toasts.showFailure(error);
    }
    await this.loadRequests();
  }

  protected async release(request: AgentRequest): Promise<void> {
    await ConversationsService.ReleaseRequest(request.id);
    await this.loadRequests();
    this.terminalRequested.emit();
  }

  private async loadRequests(): Promise<void> {
    const terminalId = this.terminalId();
    try {
      const requests =
        (await ConversationsService.PendingRequests(this.taskId(), terminalId)) ?? [];
      if (terminalId === this.terminalId()) {
        this.requests.set(requests);
      }
    } catch {
      // The requests show again at the next change.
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
