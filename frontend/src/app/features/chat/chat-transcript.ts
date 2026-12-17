import { signal } from '@angular/core';
import { Service as ConversationsService, type Message } from '@backend/features/conversations';
import { readFailure } from '@core/runtime/failure';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { remainingPending, type PendingMessage } from './pending-messages';

/** How often the transcript is checked while the agent works, and while it rests. */
const WORKING_POLL_MILLISECONDS = 700;
const RESTING_POLL_MILLISECONDS = 2500;
/** How long a sent message shows before the transcript holds it, at most. */
const PENDING_LIFETIME_MILLISECONDS = 30_000;

/** The chat the transcript is read for, and what it does with it. */
export interface TranscriptHost {
  taskId: () => string;
  terminalId: () => string;
  /** Whether the agent is at work, when the transcript is read more often. */
  busy: () => boolean;
  /** The transcript changed: the messages before, and those now. */
  changed: (previous: readonly Message[], messages: readonly Message[], terminalId: string) => void;
  /** The transcript was read. */
  read: (terminalId: string) => void;
  /** The transcript of this agent cannot be read as a chat. */
  unsupported: () => void;
}

/**
 * The transcript of the agent, read again and again, and the messages sent
 * that it does not hold yet.
 */
export class ChatTranscript {
  readonly messages = signal<Message[]>([]);
  /** The messages sent that the transcript does not hold yet. */
  readonly pending = signal<PendingMessage[]>([]);
  readonly truncated = signal(false);
  readonly loaded = signal(false);
  readonly failure = signal('');
  /** The agent asks whether to trust its folder, before it takes any message. */
  readonly asksForTrust = signal(false);
  private revision = '';
  private pendingCount = 0;
  private timer: ReturnType<typeof setTimeout> | undefined;

  constructor(private readonly host: TranscriptHost) {}

  /** Starts over with another agent. */
  restart(): void {
    this.revision = '';
    this.pending.set([]);
    this.asksForTrust.set(false);
    void this.poll();
  }

  stop(): void {
    clearTimeout(this.timer);
  }

  /** Reads the transcript after a delay, at once for none. */
  schedule(delay: number): void {
    clearTimeout(this.timer);
    this.timer = setTimeout(() => void this.poll(), delay);
  }

  /** A message just sent, shown until the transcript holds it. */
  pendingFor(text: string): PendingMessage {
    return {
      id: `pending-${++this.pendingCount}`,
      text,
      command: text.startsWith('/'),
      revision: this.revision,
      sentAt: Date.now(),
    };
  }

  addPending(entry: PendingMessage): void {
    this.pending.update((pending) => [...pending, entry]);
  }

  removePending(entry: PendingMessage): void {
    this.pending.update((pending) => pending.filter((current) => current !== entry));
  }

  /** Reads the transcript, then plans the next reading. */
  async poll(): Promise<void> {
    clearTimeout(this.timer);
    if (!inDesktopHost()) {
      return;
    }
    const terminalId = this.host.terminalId();
    try {
      const conversation = await ConversationsService.Conversation(
        this.host.taskId(),
        terminalId,
        this.revision,
      );
      if (terminalId !== this.host.terminalId()) {
        return;
      }
      this.failure.set('');
      if (!conversation.supported) {
        this.host.unsupported();
        return;
      }
      this.asksForTrust.set(conversation.asksForTrust);
      if (conversation.changed) {
        const previous = this.messages();
        this.revision = conversation.revision;
        this.messages.set(conversation.messages ?? []);
        this.settlePending(previous, this.messages());
        this.truncated.set(conversation.truncated);
        this.host.changed(previous, this.messages(), terminalId);
      } else {
        this.settlePending(this.messages(), []);
      }
      this.loaded.set(true);
      this.host.read(terminalId);
    } catch (error) {
      this.failure.set(readFailure(error).message);
    }
    const busy = this.host.busy() || this.pending().length > 0;
    this.schedule(busy ? WORKING_POLL_MILLISECONDS : RESTING_POLL_MILLISECONDS);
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
}
