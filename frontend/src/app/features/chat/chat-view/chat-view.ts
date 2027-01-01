import { runningTool, toolActivity } from '../tool-activity';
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
import {
  Service as ConversationsService,
  type Answer,
  type Request as AgentRequest,
} from '@backend/features/conversations';
import { ToastStore } from '@core/notifications/toast-store';
import { onMacOS } from '@core/runtime/desktop-host';
import { SandboxExitsStore } from '@core/workspace/sandbox-exits-store';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { matchesShortcut } from '@core/shortcuts/shortcut-format';
import { LoadingIndicator } from '@shared/loading-indicator/loading-indicator';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ChatComposer } from '../chat-composer/chat-composer';
import { ChatPreferenceStore } from '../chat-preference-store';
import { ChatMessage } from '../chat-message/chat-message';
import { ChatSearchBar } from '../chat-search-bar/chat-search-bar';
import { ChatSubagents } from '../chat-subagents/chat-subagents';
import { ChatBackgroundShells } from '../chat-background-shells/chat-background-shells';
import { BackgroundShellsStore } from '@core/workspace/background-shells-store';
import { CompactionStore } from '../compaction-store';
import { subagentEntries } from '../subagent-entries';
import { SubagentRuns } from '../subagent-runs';
import { ShellCommandRunner } from '../shell-command-runner';
import { UsageStore } from '@core/workspace/usage-store';
import { ChatPickers } from '../chat-pickers';
import { ChatRequests } from '../chat-requests';
import { keepChatAttached } from '../chat-attachment';
import { ChatTranscript } from '../chat-transcript';
import { ChatSending } from '../chat-sending';
import { ChatAgentState, SHELL_MODE_PROVIDER } from '../chat-agent-state';
import { ChatAwaitedAnswer } from '../chat-awaited-answer/chat-awaited-answer';
import { ChatWorkingLine } from '../chat-working-line/chat-working-line';
import { ExpectedWork } from '../expected-work';
import { compactionEnded, saysSomething, showsWithoutTools } from '../transcript-messages';
import { I18nStore } from '@shared/i18n/i18n-store';
import { upcomingMessages } from '../pending-messages';

/** How close to the bottom the list counts as following the latest message. */
const FOLLOW_MARGIN_PIXELS = 80;
/** The agent whose /resume and /rewind the chat shows as pickers rather than in its terminal. */
const PICKER_PROVIDER = 'claude-code';

/**
 * The chat of an agent: its transcript drawn as messages, and
 * a field whose messages are typed into the agent's terminal.
 */
@Component({
  selector: 'app-chat-view',
  providers: [SubagentRuns, ShellCommandRunner],
  imports: [
    LoadingIndicator,
    TranslatePipe,
    ChatAwaitedAnswer,
    ChatComposer,
    ChatMessage,
    ChatSearchBar,
    ChatSubagents,
    ChatBackgroundShells,
    ChatWorkingLine,
  ],
  host: { '(document:keydown)': 'searchOnShortcut($event)' },
  templateUrl: './chat-view.html',
  styleUrl: './chat-view.css',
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
  /** Whether the page around can show the terminal of the agent. */
  readonly hasTerminal = input(true);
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

  protected readonly transcript: ChatTranscript = new ChatTranscript({
    taskId: this.taskId,
    terminalId: this.terminalId,
    busy: () => this.working() || this.expectedWork.expected() || this.compacting(),
    changed: (previous, messages, terminalId) => {
      if (compactionEnded(previous, messages)) {
        this.compactions.finish(terminalId);
      }
      this.scrollToEndIfFollowing();
    },
    read: (terminalId) => {
      if (this.subagents().length > 0) {
        void this.subagentRuns.read(this.taskId(), terminalId);
      }
    },
    unsupported: () => this.unsupported.emit(),
    readsRunningCommand: (): boolean =>
      this.running() &&
      this.provider() === SHELL_MODE_PROVIDER &&
      !this.working() &&
      !this.subagentsRunning(),
    commandChanged: () => this.scrollToEndIfFollowing(),
  });
  protected readonly messages = this.transcript.messages;
  private readonly pending = this.transcript.pending;
  /** The command the user runs in the shell mode of the agent; empty for none. */
  private readonly runningCommand = this.transcript.runningCommand;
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
  private readonly expectedWork = new ExpectedWork();
  protected readonly expectingWork = this.expectedWork.expected;
  /** The questions and permission requests the agent waits on. */
  protected readonly requests = new ChatRequests({
    taskId: this.taskId,
    terminalId: this.terminalId,
    failed: (error) => this.toasts.showFailure(error),
  });
  /** The choices that /resume or /rewind open, in place of the agent's menus. */
  protected readonly pickers = new ChatPickers(
    {
      taskId: this.taskId,
      terminalId: this.terminalId,
      currentMessages: this.currentMessages,
      rewound: (messageIds) =>
        this.rewound.update((rewound) => new Set([...rewound, ...messageIds])),
      restore: (text) => this.composer().restore(text),
      refresh: () => this.transcript.schedule(0),
      failed: (error) => this.toasts.showFailure(error),
    },
    inject(I18nStore),
  );
  protected readonly exits = inject(SandboxExitsStore);
  /** The commands this agent asks to run outside its sandbox. */
  protected readonly sandboxExits = computed(() =>
    this.exits.exits().filter((exit) => exit.terminalId === this.terminalId()),
  );
  protected readonly truncated = this.transcript.truncated;
  protected readonly loaded = this.transcript.loaded;
  protected readonly failure = this.transcript.failure;
  /** Where the agent stands, and what it takes from the chat. */
  private readonly state = new ChatAgentState({
    terminalId: this.terminalId,
    running: this.running,
    provider: this.provider,
    transcript: this.transcript,
    expectingWork: this.expectedWork.expected,
    compacting: this.compacting,
    pickerShown: () => !!this.pickers.shown(),
    requestCount: () => this.requests.list().length + this.sandboxExits().length,
  });
  protected readonly working = this.state.working;
  protected readonly waiting = this.state.waiting;
  protected readonly hurriable = this.state.hurriable;
  protected readonly queueEditable = this.state.queueEditable;
  protected readonly waitingInTerminal = this.state.waitingInTerminal;
  protected readonly terminalMenuShown = this.state.terminalMenuShown;
  protected readonly promptSuggestion = this.state.promptSuggestion;
  /** The messages the user sends to the agent. */
  protected readonly sending = new ChatSending({
    taskId: this.taskId,
    terminalId: this.terminalId,
    running: this.running,
    resume: this.resume,
    transcript: this.transcript,
    expectedWork: this.expectedWork,
    compactions: this.compactions,
    queued: this.state.queued,
    queueEditable: this.queueEditable,
    openPicker: (text) => this.provider() === PICKER_PROVIDER && this.pickers.open(text),
    restore: (text) => this.composer().restore(text),
    sent: () => {
      this.following = true;
      this.scrollToEndIfFollowing();
    },
    failed: (error) => this.toasts.showFailure(error),
  });
  private wasRunning = false;
  private following = true;

  constructor() {
    this.exits.showIn(this, this.sandboxExits);
    const preferences = inject(ChatPreferenceStore);
    const commandRunner = inject(ShellCommandRunner);
    commandRunner.use((message) => void this.sending.send(message));
    effect(() => commandRunner.available.set(this.state.takesShellCommand()));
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
        this.following = true;
        this.wasRunning = false;
        this.pickers.close();
        this.searching.set(false);
        this.rewound.set(new Set());
        this.expectedWork.stop();
        this.subagentRuns.clear();
        this.transcript.restart();
      });
    });
    keepChatAttached(this.taskId, this.terminalId, this.requests);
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
        untracked(() => this.expectedWork.stop());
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
        untracked(() => void this.sending.takeBackPending());
      }
    });
    inject(DestroyRef).onDestroy(() => {
      this.transcript.stop();
      this.expectedWork.stop();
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

  /** Chooses an option of the menu the agent shows in its terminal. */
  protected async answerTerminalMenu(option: number): Promise<void> {
    const question = this.transcript.terminalMenu()?.question ?? '';
    this.transcript.terminalMenu.set(null);
    try {
      await ConversationsService.AnswerTerminalMenu(
        this.taskId(),
        this.terminalId(),
        question,
        option,
      );
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /** Answers that the user trusts the folder of the agent, which then starts. */
  protected async trustFolder(): Promise<void> {
    this.transcript.asksForTrust.set(false);
    try {
      await ConversationsService.TrustFolder(this.taskId(), this.terminalId());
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
    if (await this.requests.answer(request, answer)) {
      this.following = true;
    }
  }

  protected async release(request: AgentRequest): Promise<void> {
    await this.requests.release(request);
    this.terminalRequested.emit();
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
