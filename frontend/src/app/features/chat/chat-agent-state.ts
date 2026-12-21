import { computed, inject, type Signal } from '@angular/core';
import { TaskStatus } from '@backend/domain';
import type { TerminalMenu } from '@backend/features/conversations';
import { AgentStatusesStore } from '@core/workspace/agent-statuses-store';
import { PromptSuggestionsStore } from '@core/workspace/prompt-suggestions-store';
import type { ChatTranscript } from './chat-transcript';
import { SEND_NOW_PROVIDER } from './send-now-shortcut';
import { ROLE_QUEUED } from './transcript-messages';

/** The agent whose shell mode keeps a command out of its transcript until it ends. */
export const SHELL_MODE_PROVIDER = 'claude-code';

/** The agent whose suggestions are read in its terminal. */
const SUGGESTION_PROVIDER = 'claude-code';

/** What the state of the agent is read from. */
export interface AgentStateHost {
  terminalId: () => string;
  running: () => boolean;
  provider: () => string;
  transcript: ChatTranscript;
  /** A message was just sent: the agent is shown at work before its status tells. */
  expectingWork: () => boolean;
  compacting: () => boolean;
  /** Whether a picker of /resume or /rewind shows. */
  pickerShown: () => boolean;
  /** How many questions and permission requests the agent waits on. */
  requestCount: () => number;
}

/**
 * Where the agent of a chat stands: at work, waiting on the user, and what it
 * takes from the chat then. Built in the injection context of the chat.
 */
export class ChatAgentState {
  private readonly statuses = inject(AgentStatusesStore);
  private readonly promptSuggestions = inject(PromptSuggestionsStore);
  private readonly status = computed(() => this.statuses.statusOf(this.host.terminalId()));
  readonly working: Signal<boolean>;
  readonly waiting: Signal<boolean>;
  /** Whether the agent works and can take a message before its turn ends. */
  readonly hurriable: Signal<boolean>;
  /** The messages that wait in the queue of the agent, not sent to it yet. */
  readonly queued: Signal<ReturnType<ChatTranscript['messages']>>;
  /** Whether the queued messages can come back to the field, to be edited. */
  readonly queueEditable: Signal<boolean>;
  /**
   * Whether the agent waits on something only its terminal shows, such as a
   * permission: a tool it started and did not finish. A turn that ends on a
   * question in words is answered from the chat.
   */
  readonly waitingInTerminal: Signal<boolean>;
  /** The menu the agent waits on in its terminal, such as a plan to approve, shown while it runs. */
  readonly terminalMenuShown: Signal<TerminalMenu | undefined>;
  /** Whether the agent rests at its prompt, where a shell command runs at once. */
  readonly takesShellCommand: Signal<boolean>;
  /** The next message the agent suggests in its terminal, once its turn ended. */
  readonly promptSuggestion: Signal<string>;

  constructor(private readonly host: AgentStateHost) {
    const transcript = host.transcript;
    this.working = computed(() => host.running() && this.status() === TaskStatus.TaskStatusRunning);
    this.waiting = computed(
      () => host.running() && this.status() === TaskStatus.TaskStatusWaitingForInput,
    );
    this.hurriable = computed(() => this.working() && host.provider() === SEND_NOW_PROVIDER);
    this.queued = computed(() =>
      transcript.messages().filter((message) => message.role === ROLE_QUEUED),
    );
    this.queueEditable = computed(
      () => host.running() && host.provider() === SEND_NOW_PROVIDER && this.queued().length > 0,
    );
    this.waitingInTerminal = computed(() => {
      if (host.running() && transcript.asksForTrust()) {
        return true;
      }
      if (!this.waiting()) {
        return false;
      }
      const last = transcript.messages().at(-1);
      const part = last?.role === 'assistant' ? last.parts?.at(-1) : undefined;
      return !!part?.tool && !part.tool.done;
    });
    this.terminalMenuShown = computed(() =>
      host.running() ? (transcript.terminalMenu() ?? undefined) : undefined,
    );
    this.takesShellCommand = computed(
      () =>
        host.running() &&
        host.provider() === SHELL_MODE_PROVIDER &&
        !this.working() &&
        !host.expectingWork() &&
        !host.compacting() &&
        !this.waitingInTerminal() &&
        !transcript.terminalMenu() &&
        !host.pickerShown() &&
        host.requestCount() === 0 &&
        transcript.pending().length === 0 &&
        !transcript.runningCommand(),
    );
    this.promptSuggestion = computed(() =>
      host.running() &&
      host.provider() === SUGGESTION_PROVIDER &&
      transcript.messages().length > 0 &&
      transcript.pending().length === 0 &&
      !this.working() &&
      !host.expectingWork() &&
      !this.waitingInTerminal()
        ? this.promptSuggestions.ofTerminal(host.terminalId())
        : '',
    );
  }
}
