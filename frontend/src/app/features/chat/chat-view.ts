import { runningTool, toolActivity } from './tool-activity';
import {
  Component,
  DestroyRef,
  ElementRef,
  afterRenderEffect,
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
  type TerminalMenu,
  type Request as AgentRequest,
} from '@backend/features/conversations';
import { ToastStore } from '@core/notifications/toast-store';
import { readFailure } from '@core/runtime/failure';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { inDesktopHost, onMacOS } from '@core/runtime/desktop-host';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { matchesShortcut } from '@core/shortcuts/shortcut-format';
import { Icon } from '@shared/icon';
import { LoadingIndicator } from '@shared/loading-indicator';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ChatComposer } from './chat-composer';
import { ChatPreferenceStore } from './chat-preference-store';
import { ChatMessage } from './chat-message';
import { ChatRequest } from './chat-request';
import { ChatSearchBar } from './chat-search-bar';
import { ChatSubagents } from './chat-subagents';
import { ChatBackgroundShells } from './chat-background-shells';
import { BackgroundShellsStore } from '@core/workspace/background-shells-store';
import { PromptSuggestionsStore } from '@core/workspace/prompt-suggestions-store';
import { CompactionStore, isCompactCommand } from './compaction-store';
import { SEND_NOW_PROVIDER } from './send-now-shortcut';
import { subagentEntries } from './subagent-entries';
import { SubagentRuns } from './subagent-runs';
import { ShellCommandRunner } from './shell-command-runner';
import { ChatPicker, type PickerOption } from './chat-picker';
import { UsageStore } from '@core/workspace/usage-store';
import { I18nStore } from '@shared/i18n/i18n-store';
import { timeSince } from '@shared/time-since';
import { remainingPending, upcomingMessages, type PendingMessage } from './pending-messages';

/** How often the transcript is checked while the agent works, and while it rests. */
const WORKING_POLL_MILLISECONDS = 700;
const RESTING_POLL_MILLISECONDS = 2500;
/** How often the chat tells again that it shows the agent, should the backend have missed it. */
const ATTACH_INTERVAL_MILLISECONDS = 15_000;
/** How close to the bottom the list counts as following the latest message. */
const FOLLOW_MARGIN_PIXELS = 80;
/** How long a sent message shows before the transcript holds it, at most. */
const PENDING_LIFETIME_MILLISECONDS = 30_000;
/** How long the chat shows the agent at work after a message, before its status says so. */
const EXPECTED_WORK_MILLISECONDS = 10_000;

/** The agent whose /resume and /rewind the chat shows as pickers rather than in its terminal. */
const PICKER_PROVIDER = 'claude-code';

/** The agent whose shell mode keeps a command out of its transcript until it ends. */
const SHELL_MODE_PROVIDER = 'claude-code';

/** The agent whose suggestions are read in its terminal. */
const SUGGESTION_PROVIDER = 'claude-code';

/** A choice the chat waits on, with what to do once made. */
interface Picker {
  title: string;
  emptyText: string;
  options: PickerOption[];
  choose: (index: number) => void;
}

/** The words of a message, without its images and tools. */
function textOf(message: Message): string {
  return (message.parts ?? [])
    .filter((part) => part.kind === 'text')
    .map((part) => part.text)
    .join('\n');
}

/** Tells whether a message holds words, rather than only tools and reasoning. */
/** Whether a message shows anything once its tool calls are hidden. */
function showsWithoutTools(message: Message): boolean {
  return message.role !== 'assistant' || (message.parts ?? []).some((part) => part.kind !== 'tool');
}

function saysSomething(message: Message): boolean {
  return (
    message.role !== 'assistant' ||
    (message.parts ?? []).some((part) => part.kind === 'text' && part.text.trim() !== '')
  );
}

/** The notice the transcript holds once the agent compacted its conversation. */
const COMPACTED_NOTICE = 'Conversation compacted';

/** Tells whether the transcript gained the notice of a compaction. */
function compactionEnded(previous: readonly Message[], messages: readonly Message[]): boolean {
  const known = new Set(previous.map((message) => message.id));
  return messages.some(
    (message) =>
      !known.has(message.id) &&
      message.role === 'notice' &&
      message.parts?.[0]?.text === COMPACTED_NOTICE,
  );
}

/**
 * The experimental chat of an agent: its transcript drawn as messages, and
 * a field whose messages are typed into the agent's terminal.
 */
@Component({
  selector: 'app-chat-view',
  providers: [SubagentRuns, ShellCommandRunner],
  imports: [
    Icon,
    LoadingIndicator,
    TranslatePipe,
    ChatComposer,
    ChatMessage,
    ChatRequest,
    ChatSearchBar,
    ChatSubagents,
    ChatBackgroundShells,
    ChatPicker,
  ],
  host: { '(document:keydown)': 'searchOnShortcut($event)' },
  template: `
    @if (searching()) {
      <app-chat-search-bar [list]="list" (closed)="closeSearch()" />
    }
    <div class="messages" #list (scroll)="trackScroll()">
      @if (truncated()) {
        <p class="note">{{ 'Older messages are in the terminal' | t }}</p>
      }
      @for (message of shownMessages(); track message.id + $index) {
        <app-chat-message
          [message]="message"
          [taskId]="taskId()"
          [terminalId]="terminalId()"
          [simple]="simple()"
          [toolsHidden]="toolsHidden()"
          [hurriable]="hurriable()"
          [editable]="queueEditable()"
          (hurried)="sendNow('')"
          (edited)="takeBackQueued()"
        />
      } @empty {
        @if (loaded()) {
          <p class="note empty">{{ 'Write to the agent below to start' | t }}</p>
        } @else {
          <app-loading-indicator label="Reading the conversation…" />
        }
      }
      @if (failure()) {
        <p class="note failure">{{ failure() }}</p>
      }
      @if (compacting()) {
        <p class="working"><span class="spinner"></span>{{ 'Compacting the conversation…' | t }}</p>
      } @else if (working() || expectingWork()) {
        <p class="working">
          <span class="dot"></span>
          @if (speakerName()) {
            {{ '{name} is working…' | t: { name: speakerName() } }}
          } @else {
            {{ 'The agent is working…' | t }}
          }
          @if ((simple() || toolsHidden()) && currentActivity(); as activity) {
            <span class="activity" [title]="activity">{{ activity }}</span>
          }
        </p>
      }
    </div>
    @if (picker(); as shown) {
      <div class="requests">
        <app-chat-picker
          [title]="shown.title"
          [emptyText]="shown.emptyText"
          [options]="shown.options"
          (chosen)="shown.choose($event)"
          (cancelled)="picker.set(undefined)"
        />
      </div>
    } @else if (terminalMenuShown(); as menu) {
      <div class="requests">
        <app-chat-picker
          [title]="menu.question || 'The agent is asking you something in its terminal'"
          emptyText=""
          cancelLabel="Answer in the terminal"
          [options]="menu.options ?? []"
          (chosen)="answerTerminalMenu($event)"
          (cancelled)="terminalRequested.emit()"
        />
      </div>
    } @else if (requests().length > 0) {
      <div class="requests">
        @for (request of requests(); track request.id) {
          <app-chat-request
            [request]="request"
            (answered)="answer(request, $event)"
            (released)="release(request)"
          />
        }
      </div>
    } @else if (waitingInTerminal()) {
      <div class="waiting">
        <app-icon name="question" [size]="14" />
        <span>{{ 'The agent is asking you something in its terminal' | t }}</span>
        <button type="button" class="button small primary" (click)="terminalRequested.emit()">
          {{ 'Answer in the terminal' | t }}
        </button>
      </div>
    }
    <div class="dock">
      @if (subagentsRunning()) {
        <app-chat-subagents
          [taskId]="taskId()"
          [terminalId]="terminalId()"
          [entries]="subagents()"
        />
      }
      @if (running() && shells().length > 0) {
        <app-chat-background-shells [terminalId]="terminalId()" [shells]="shells()" />
      }
    </div>
    <app-chat-composer
      #composer
      [taskId]="taskId()"
      [terminalId]="terminalId()"
      [provider]="provider()"
      [agentName]="agentName()"
      [worktreePath]="worktreePath()"
      [working]="working()"
      [running]="running()"
      [disabled]="!running() && !resume()"
      [held]="resuming()"
      [hurriable]="hurriable()"
      [promptSuggestion]="promptSuggestion()"
      [queueEditable]="queueEditable()"
      [placeholder]="
        running() || resume()
          ? 'Message the agent, tag @files, or use /commands'
          : 'Start the agent to write to it'
      "
      (sent)="send($event)"
      (sentNow)="sendNow($event)"
      (queueEdited)="takeBackQueued()"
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
      position: relative;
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
    .activity {
      min-width: 0;
      overflow: hidden;
      color: var(--color-text-muted);
      text-overflow: ellipsis;
      white-space: nowrap;
    }
    .activity::before {
      content: '· ';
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
    .spinner {
      width: 12px;
      height: 12px;
      border: 1.5px solid var(--color-border-strong);
      border-top-color: var(--color-info);
      border-radius: 50%;
      animation: spin 0.8s linear infinite;
    }
    @keyframes spin {
      to {
        transform: rotate(360deg);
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
      flex-wrap: wrap;
      gap: var(--space-3);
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
  /** Whether the pane of the chat has the focus, which its message field then takes. */
  readonly focused = input(false);
  /** Each new value takes the focus again, even when the pane already has it. */
  readonly focusRequest = input(0);
  /** The only chat on screen: it answers the keyboard when nothing else has the focus. */
  readonly alone = input(false);
  /** Runs a stopped agent again with a message; without it, the chat only reads. */
  readonly resume = input<(message: string) => Promise<void>>();
  /** A message is starting the agent again: the next one waits for it. */
  protected readonly resuming = signal(false);
  readonly provider = input('');
  readonly worktreePath = input('');
  /** Shows only what the user and the agent say, without the tools and the reasoning. */
  readonly simple = input(false);
  private readonly chatPreferences = inject(ChatPreferenceStore);
  /** What the agent does now, shown where its tools are hidden. */
  protected readonly currentActivity = computed(() => {
    const tool = runningTool(this.messages());
    return tool ? toolActivity(tool) : '';
  });
  /** The name the agent goes by in the chat, such as the name of a bot. */
  readonly speakerName = input('');
  /** Asks to show the terminal, where the agent waits for an answer. */
  readonly terminalRequested = output();
  /** Tells that this agent's transcript cannot be read as a chat. */
  readonly unsupported = output();

  private readonly statuses = inject(AgentStatusesStore);
  private readonly agents = inject(AgentsStore);
  protected readonly agentName = computed(() => this.agents.displayName(this.provider()));
  private readonly subagentRuns = inject(SubagentRuns);
  /**
   * Subagents show while one works; a call cut short by a stopped agent never
   * ends in the transcript, so the agent must be at work too. Those in the
   * background work on after its turn.
   */
  protected readonly subagents = computed(() =>
    subagentEntries(this.messages(), this.subagentRuns.runs(), this.working() || this.waiting()),
  );
  protected readonly subagentsRunning = computed(
    () => this.running() && this.subagents().some((entry) => entry.running),
  );
  private readonly toasts = inject(ToastStore);
  private readonly promptSuggestions = inject(PromptSuggestionsStore);
  private readonly compactions = inject(CompactionStore);
  private readonly backgroundShells = inject(BackgroundShellsStore);
  /** The commands the agent left running in the background. */
  protected readonly shells = computed(() => this.backgroundShells.ofTerminal(this.terminalId()));
  /** The agent sums its conversation up, which takes up to a minute or two. */
  protected readonly compacting = computed(() => this.compactions.isCompacting(this.terminalId()));
  private readonly list = viewChild.required<ElementRef<HTMLElement>>('list');
  private readonly composer = viewChild.required<ChatComposer>('composer');
  private readonly searchBar = viewChild(ChatSearchBar);
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef).nativeElement;
  /** Whether the search of the conversation shows. */
  protected readonly searching = signal(false);

  protected readonly messages = signal<Message[]>([]);
  /** The model the latest /model command switched to, as the transcript tells it. */
  private readonly switchedModel = computed(() => {
    for (const message of [...this.messages()].reverse()) {
      const part = message.parts?.find((candidate) => candidate.model);
      if (part?.model) {
        return { model: part.model, modelId: part.modelId ?? '', time: message.time };
      }
    }
    return undefined;
  });
  /** The messages sent that the transcript does not hold yet. */
  private readonly pending = signal<PendingMessage[]>([]);
  /** The command the user runs in the shell mode of the agent; empty for none. */
  private readonly runningCommand = signal('');
  /**
   * The messages a rewind took back. Claude Code keeps them in its transcript,
   * where only its next messages leave them on a branch of their own.
   * shortcut: forgotten when the chat closes, after which they show again; read the branches of the transcript if that matters.
   */
  private readonly rewound = signal<ReadonlySet<string>>(new Set());
  /** The messages of the conversation as the agent goes on with it. */
  private readonly currentMessages = computed(() =>
    this.messages().filter((message) => !this.rewound().has(message.id)),
  );
  /** The user chose to hide the tool calls, in the settings. */
  protected readonly toolsHidden = computed(() => this.chatPreferences.toolsHidden());
  protected readonly shownMessages = computed(() => [
    ...(this.simple()
      ? this.currentMessages().filter(saysSomething)
      : this.toolsHidden()
        ? this.currentMessages().filter(showsWithoutTools)
        : this.currentMessages()),
    ...upcomingMessages(this.pending(), this.runningCommand()),
  ]);
  /** A message was just sent: the agent is shown at work before its status tells. */
  protected readonly expectingWork = signal(false);
  private expectingWorkTimer: ReturnType<typeof setTimeout> | undefined;
  private pendingCount = 0;
  /** The questions and permission requests the agent waits on. */
  protected readonly requests = signal<AgentRequest[]>([]);
  /** The choice that /resume or /rewind opened, in place of the agent's menu. */
  protected readonly picker = signal<Picker | undefined>(undefined);
  private readonly i18n = inject(I18nStore);
  protected readonly truncated = signal(false);
  protected readonly loaded = signal(false);
  protected readonly failure = signal('');
  private readonly status = computed(() => this.statuses.statusOf(this.terminalId()));
  protected readonly working = computed(
    () => this.running() && this.status() === TaskStatus.TaskStatusRunning,
  );
  /** Whether the agent works and can take a message before its turn ends. */
  protected readonly hurriable = computed(
    () => this.working() && this.provider() === SEND_NOW_PROVIDER,
  );
  /** The next message the agent suggests in its terminal, once its turn ended. */
  protected readonly promptSuggestion = computed(() =>
    this.running() &&
    this.provider() === SUGGESTION_PROVIDER &&
    this.messages().length > 0 &&
    this.pending().length === 0 &&
    !this.working() &&
    !this.expectingWork() &&
    !this.waitingInTerminal()
      ? this.promptSuggestions.ofTerminal(this.terminalId())
      : '',
  );
  protected readonly waiting = computed(
    () => this.running() && this.status() === TaskStatus.TaskStatusWaitingForInput,
  );
  /** The messages that wait in the queue of the agent, not sent to it yet. */
  private readonly queued = computed(() =>
    this.messages().filter((message) => message.role === ROLE_QUEUED),
  );
  /** Whether the queued messages can come back to the field, to be edited. */
  protected readonly queueEditable = computed(
    () => this.running() && this.provider() === SEND_NOW_PROVIDER && this.queued().length > 0,
  );
  /**
   * Whether the agent waits on something only its terminal shows, such as a
   * permission: a tool it started and did not finish. A turn that ends on a
   * question in words is answered from the chat.
   */
  protected readonly waitingInTerminal = computed(() => {
    if (this.running() && this.asksForTrust()) {
      return true;
    }
    if (!this.waiting()) {
      return false;
    }
    const last = this.messages().at(-1);
    const part = last?.role === 'assistant' ? last.parts?.at(-1) : undefined;
    return !!part?.tool && !part.tool.done;
  });
  /** Whether the agent rests at its prompt, where a shell command runs at once. */
  private readonly takesShellCommand = computed(
    () =>
      this.running() &&
      this.provider() === SHELL_MODE_PROVIDER &&
      !this.working() &&
      !this.expectingWork() &&
      !this.compacting() &&
      !this.waitingInTerminal() &&
      !this.terminalMenu() &&
      !this.picker() &&
      this.requests().length === 0 &&
      this.pending().length === 0 &&
      !this.runningCommand(),
  );
  /** The agent asks whether to trust its folder, before it takes any message. */
  private readonly asksForTrust = signal(false);
  /** The menu the agent waits on in its terminal, such as a plan to approve, that the chat answers. */
  private readonly terminalMenu = signal<TerminalMenu | null>(null);
  /** The menu, shown while the agent runs. */
  protected readonly terminalMenuShown = computed(() =>
    this.running() ? (this.terminalMenu() ?? undefined) : undefined,
  );
  private wasRunning = false;
  private revision = '';
  private following = true;
  private timer: ReturnType<typeof setTimeout> | undefined;

  constructor() {
    const preferences = inject(ChatPreferenceStore);
    const commandRunner = inject(ShellCommandRunner);
    commandRunner.use((message) => void this.send(message));
    effect(() => commandRunner.available.set(this.takesShellCommand()));
    const usage = inject(UsageStore);
    effect(() => {
      const switched = this.switchedModel();
      if (switched) {
        untracked(() => usage.noteModelSwitch(this.terminalId(), switched));
      }
    });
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
        this.pending.set([]);
        this.runningCommand.set('');
        this.asksForTrust.set(false);
        this.terminalMenu.set(null);
        this.wasRunning = false;
        this.picker.set(undefined);
        this.searching.set(false);
        this.rewound.set(new Set());
        this.stopExpectingWork();
        this.subagentRuns.clear();
        void this.poll();
      });
    });
    // While the chat shows the agent, its questions wait for an answer here,
    // even while the window is hidden and its timers are stopped.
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
        // Hidden with its task, the chat still takes the agent's questions;
        // only switching the pane to its terminal hands them to it.
        if (
          !preferences.enabled() ||
          !preferences.supports(terminalId) ||
          preferences.showsTerminal(terminalId)
        ) {
          void ConversationsService.DetachChat(taskId, terminalId).catch(() => undefined);
        }
        this.requests.set([]);
      });
    });
    // Without this, the keyboard would stay in the terminal beside the chat.
    afterRenderEffect(() => {
      this.focusRequest();
      this.running();
      // What the user clicks in the chat, such as a field or a text to select, keeps the focus.
      if (
        this.focused() &&
        !this.host.contains(document.activeElement) &&
        !this.host.matches(':active')
      ) {
        untracked(() => this.composer().focus());
      }
    });
    // The agent's own status takes over once it tells the turn started.
    effect(() => {
      if (this.working() || this.waiting() || !this.running()) {
        untracked(() => this.stopExpectingWork());
      }
    });
    effect(() => {
      if (!this.running()) {
        const terminalId = this.terminalId();
        untracked(() => this.compactions.finish(terminalId));
      }
    });
    effect(() => {
      const running = this.running();
      const stopped = this.wasRunning && !running;
      this.wasRunning = running;
      if (stopped) {
        untracked(() => void this.takeBackPending());
      }
    });
    inject(DestroyRef).onDestroy(() => {
      clearTimeout(this.timer);
      clearTimeout(this.expectingWorkTimer);
    });
  }

  /** Ctrl+F or Cmd+F searches the conversation; pressed again, it selects the search. */
  protected searchOnShortcut(event: KeyboardEvent): void {
    const pressed =
      matchesShortcut(event, 'Mod+F') || (onMacOS() && matchesShortcut(event, 'Control+F'));
    if (!pressed || event.defaultPrevented || !this.answersKeyboard(event.target)) {
      return;
    }
    event.preventDefault();
    this.searching.set(true);
    this.searchBar()?.focus();
  }

  /**
   * Whether a key is for this chat. A click on a message leaves the focus on
   * the page, so the chat also takes the keys that no field nor dialog does.
   */
  private answersKeyboard(target: EventTarget | null): boolean {
    if (!(target instanceof Element) || this.host.contains(target)) {
      return target !== null;
    }
    return (
      (this.focused() || this.alone()) &&
      !target.closest('input, textarea, select, [contenteditable]') &&
      !document.querySelector('[aria-modal="true"]')
    );
  }

  protected closeSearch(): void {
    this.searching.set(false);
    this.composer().focus();
  }

  protected trackScroll(): void {
    const list = this.list().nativeElement;
    this.following = list.scrollHeight - list.scrollTop - list.clientHeight < FOLLOW_MARGIN_PIXELS;
  }

  /**
   * Shows the message at once, then types it into the agent's terminal; the
   * transcript replaces it once the agent wrote it there.
   */
  protected async send(text: string, now = false): Promise<void> {
    if (this.openPicker(text)) {
      return;
    }
    this.following = true;
    const terminalId = this.terminalId();
    const entry: PendingMessage = {
      id: `pending-${++this.pendingCount}`,
      text,
      command: text.startsWith('/'),
      revision: this.revision,
      sentAt: Date.now(),
    };
    // A compaction shows as such until it ends, rather than as a sent command.
    const compacting = isCompactCommand(text);
    if (compacting) {
      this.compactions.start(terminalId);
    } else {
      this.pending.update((pending) => [...pending, entry]);
    }
    if (!entry.command) {
      this.startExpectingWork();
    }
    this.scrollToEndIfFollowing();
    try {
      await this.deliver(terminalId, text, now);
      this.schedule(0);
    } catch (error) {
      if (terminalId === this.terminalId()) {
        this.pending.update((pending) => pending.filter((current) => current !== entry));
        this.stopExpectingWork();
        if (compacting) {
          this.compactions.finish(terminalId);
        }
        this.composer().restore(text);
      }
      this.toasts.showFailure(error);
    }
  }

  /** Opens the picker of /resume or /rewind sent alone, and tells whether it did. */
  private openPicker(text: string): boolean {
    if (!this.running() || this.provider() !== PICKER_PROVIDER) {
      return false;
    }
    if (text === '/resume') {
      void this.pickConversation();
    } else if (text === '/rewind') {
      this.pickMessage();
    }
    return text === '/resume' || text === '/rewind';
  }

  private async pickConversation(): Promise<void> {
    try {
      const conversations =
        (await ConversationsService.PastConversations(this.taskId(), this.terminalId())) ?? [];
      const language = this.i18n.language();
      this.picker.set({
        title: 'Resume a conversation',
        emptyText: 'No other conversation to resume',
        options: conversations.map((conversation) => ({
          label: conversation.firstMessage || this.i18n.t('No message'),
          detail: timeSince(conversation.updatedAt, language),
        })),
        choose: (index) => void this.resumeConversation(conversations[index].sessionIdentifier),
      });
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  private async resumeConversation(sessionIdentifier: string): Promise<void> {
    this.picker.set(undefined);
    try {
      await ConversationsService.Send(
        this.taskId(),
        this.terminalId(),
        `/resume ${sessionIdentifier}`,
      );
      this.schedule(0);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /** Offers the user's messages, the latest first, to go back to before one. */
  private pickMessage(): void {
    const sent = this.currentMessages()
      .filter((message) => message.role === 'user')
      .reverse();
    const language = this.i18n.language();
    this.picker.set({
      title: 'Go back to before a message',
      emptyText: 'No message to go back to',
      options: sent.map((message) => ({
        label: textOf(message),
        detail: message.time ? timeSince(message.time, language) : undefined,
      })),
      choose: (index) => this.pickRestore(index + 1, sent[index]),
    });
  }

  private pickRestore(messagesBack: number, message: Message): void {
    this.picker.set({
      title: 'What goes back?',
      emptyText: '',
      options: [
        { label: this.i18n.t('The conversation') },
        {
          label: this.i18n.t('The code and the conversation'),
          detail: this.i18n.t('The files the agent changed since go back too'),
        },
      ],
      choose: (index) => void this.rewind(messagesBack, index === 1, message),
    });
  }

  /** Goes back to before a message, which returns to the field to be sent again. */
  private async rewind(
    messagesBack: number,
    restoreCode: boolean,
    message: Message,
  ): Promise<void> {
    this.picker.set(undefined);
    try {
      await ConversationsService.Rewind(
        this.taskId(),
        this.terminalId(),
        messagesBack,
        restoreCode,
      );
      const messages = this.currentMessages();
      const start = messages.findIndex((current) => current.id === message.id);
      const takenBack = start < 0 ? [] : messages.slice(start).map((taken) => taken.id);
      this.rewound.update((rewound) => new Set([...rewound, ...takenBack]));
      this.composer().restore(textOf(message));
      this.schedule(0);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /** Has the agent take the waiting messages now, and the given one if any. */
  protected async sendNow(text: string): Promise<void> {
    if (text) {
      await this.send(text, true);
      return;
    }
    try {
      await ConversationsService.SendNow(this.taskId(), this.terminalId(), '');
      this.schedule(0);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /**
   * Takes the queued messages back from the agent to the field, where they
   * are edited and sent again, as the up arrow does in Claude Code.
   */
  protected async takeBackQueued(): Promise<void> {
    const queued = this.queued();
    if (!this.queueEditable()) {
      return;
    }
    const text = queued.map(queuedText).join('\n');
    try {
      await ConversationsService.TakeBackQueued(this.taskId(), this.terminalId(), text);
    } catch (error) {
      this.toasts.showFailure(error);
      return;
    }
    const taken = new Set(queued);
    this.messages.update((messages) => messages.filter((message) => !taken.has(message)));
    this.composer().restore(text);
    this.schedule(0);
  }

  /** Types the message into the agent, or starts a stopped agent again with it. */
  private async deliver(terminalId: string, text: string, now: boolean): Promise<void> {
    const resume = this.resume();
    if (this.running() || !resume) {
      const taskId = this.taskId();
      await (now
        ? ConversationsService.SendNow(taskId, terminalId, text)
        : ConversationsService.Send(taskId, terminalId, text));
      return;
    }
    this.resuming.set(true);
    try {
      await resume(text);
    } finally {
      this.resuming.set(false);
    }
  }

  private startExpectingWork(): void {
    clearTimeout(this.expectingWorkTimer);
    this.expectingWork.set(true);
    this.expectingWorkTimer = setTimeout(
      () => this.expectingWork.set(false),
      EXPECTED_WORK_MILLISECONDS,
    );
  }

  private stopExpectingWork(): void {
    clearTimeout(this.expectingWorkTimer);
    this.expectingWork.set(false);
  }

  /** Drops the sent messages the transcript now holds, or that waited too long. */
  private settlePending(previous: readonly Message[], messages: readonly Message[]): void {
    if (this.pending().length === 0) {
      return;
    }
    const knownIds = new Set(previous.map((message) => message.id));
    const now = Date.now();
    this.pending.set(
      remainingPending(this.pending(), messages, knownIds, this.revision).filter(
        (entry) => now - entry.sentAt < PENDING_LIFETIME_MILLISECONDS,
      ),
    );
  }

  /** Returns to the field the messages an agent stopped without reading. */
  private async takeBackPending(): Promise<void> {
    const terminalId = this.terminalId();
    // The agent may have written them to its transcript just before.
    await this.poll();
    if (terminalId !== this.terminalId() || this.running()) {
      return;
    }
    const unread = this.pending().filter((entry) => !entry.command);
    this.pending.set([]);
    if (unread.length > 0) {
      this.composer().restore(unread.map((entry) => entry.text).join('\n'));
    }
  }

  /** Chooses an option of the menu the agent shows in its terminal. */
  protected async answerTerminalMenu(option: number): Promise<void> {
    this.terminalMenu.set(null);
    try {
      await ConversationsService.AnswerTerminalMenu(this.taskId(), this.terminalId(), option);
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
      // Read first: once the command ended, the transcript read next holds it.
      const command = await this.readRunningCommand(terminalId);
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
      this.asksForTrust.set(conversation.asksForTrust);
      this.terminalMenu.set(conversation.asksInTerminal ?? null);
      if (command !== this.runningCommand()) {
        this.runningCommand.set(command);
        this.scrollToEndIfFollowing();
      }
      if (conversation.changed) {
        const previous = this.messages();
        this.revision = conversation.revision;
        this.messages.set(conversation.messages ?? []);
        this.settlePending(previous, this.messages());
        if (compactionEnded(previous, this.messages())) {
          this.compactions.finish(terminalId);
        }
        this.truncated.set(conversation.truncated);
        this.scrollToEndIfFollowing();
      } else {
        this.settlePending(this.messages(), []);
      }
      this.loaded.set(true);
      if (this.subagents().length > 0) {
        void this.subagentRuns.read(this.taskId(), terminalId);
      }
    } catch (error) {
      this.failure.set(readFailure(error).message);
    }
    const busy =
      this.working() || this.expectingWork() || this.compacting() || this.pending().length > 0;
    this.schedule(busy ? WORKING_POLL_MILLISECONDS : RESTING_POLL_MILLISECONDS);
  }

  /** The shell command of the user, as the agent itself runs its own only while at work. */
  private async readRunningCommand(terminalId: string): Promise<string> {
    if (
      !this.running() ||
      this.provider() !== SHELL_MODE_PROVIDER ||
      this.working() ||
      this.subagentsRunning()
    ) {
      return '';
    }
    try {
      return await ConversationsService.RunningCommand(this.taskId(), terminalId);
    } catch {
      return '';
    }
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

/** The role the transcript gives the messages that wait in the agent's queue. */
const ROLE_QUEUED = 'queued';

/** The words of a queued message, as typed. */
function queuedText(message: Message): string {
  return (message.parts ?? [])
    .filter((part) => part.kind !== 'image')
    .map((part) => part.text)
    .join('\n');
}
