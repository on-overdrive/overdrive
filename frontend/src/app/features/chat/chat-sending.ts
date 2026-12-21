import { signal, type Signal } from '@angular/core';
import { Service as ConversationsService, type Message } from '@backend/features/conversations';
import type { ChatTranscript } from './chat-transcript';
import type { CompactionStore } from './compaction-store';
import { isCompactCommand } from './compaction-store';
import type { ExpectedWork } from './expected-work';
import { queuedText } from './transcript-messages';

/** The chat that sends the messages, and what the sending tells it. */
export interface SendingHost {
  taskId: () => string;
  terminalId: () => string;
  running: () => boolean;
  /** Runs a stopped agent again with a message; without it, the chat only reads. */
  resume: () => ((message: string) => Promise<void>) | undefined;
  transcript: ChatTranscript;
  expectedWork: ExpectedWork;
  compactions: CompactionStore;
  /** The messages waiting in the queue of the agent, and whether they come back to the field. */
  queued: Signal<Message[]>;
  queueEditable: Signal<boolean>;
  /** Opens a picker in place of the command, such as /resume; false for none. */
  openPicker: (text: string) => boolean;
  /** Puts a text back in the message field. */
  restore: (text: string) => void;
  /** A message was sent: the chat follows the latest one. */
  sent: () => void;
  failed: (error: unknown) => void;
}

/**
 * The messages the user sends to the agent: shown at once, typed into its
 * terminal, and given back to the field when the agent does not take them.
 */
export class ChatSending {
  /** A message is starting the agent again: the next one waits for it. */
  readonly resuming = signal(false);

  constructor(private readonly host: SendingHost) {}

  /**
   * Shows the message at once, then types it into the agent's terminal; the
   * transcript replaces it once the agent wrote it there.
   */
  async send(text: string, now = false): Promise<void> {
    const host = this.host;
    if (host.running() && host.openPicker(text)) {
      return;
    }
    const terminalId = host.terminalId();
    const entry = host.transcript.pendingFor(text);
    // A compaction shows as such until it ends, rather than as a sent command.
    const compacting = isCompactCommand(text);
    if (compacting) {
      host.compactions.start(terminalId);
    } else {
      host.transcript.addPending(entry);
    }
    if (!entry.command) {
      host.expectedWork.start();
    }
    host.sent();
    try {
      await this.deliver(terminalId, text, now);
      host.transcript.schedule(0);
    } catch (error) {
      if (terminalId === host.terminalId()) {
        host.transcript.removePending(entry);
        host.expectedWork.stop();
        if (compacting) {
          host.compactions.finish(terminalId);
        }
        host.restore(text);
      }
      host.failed(error);
    }
  }

  /** Has the agent take the waiting messages now, and the given one if any. */
  async sendNow(text: string): Promise<void> {
    if (text) {
      await this.send(text, true);
      return;
    }
    try {
      await ConversationsService.SendNow(this.host.taskId(), this.host.terminalId(), '');
      this.host.transcript.schedule(0);
    } catch (error) {
      this.host.failed(error);
    }
  }

  /**
   * Takes the queued messages back from the agent to the field, where they
   * are edited and sent again, as the up arrow does in Claude Code.
   */
  async takeBackQueued(): Promise<void> {
    const host = this.host;
    const queued = host.queued();
    if (!host.queueEditable()) {
      return;
    }
    const text = queued.map(queuedText).join('\n');
    try {
      await ConversationsService.TakeBackQueued(host.taskId(), host.terminalId(), text);
    } catch (error) {
      host.failed(error);
      return;
    }
    const taken = new Set(queued);
    host.transcript.messages.update((messages) =>
      messages.filter((message) => !taken.has(message)),
    );
    host.restore(text);
    host.transcript.schedule(0);
  }

  /** Returns to the field the messages an agent stopped without reading. */
  async takeBackPending(): Promise<void> {
    const host = this.host;
    const terminalId = host.terminalId();
    // The agent may have written them to its transcript just before.
    await host.transcript.poll();
    if (terminalId !== host.terminalId() || host.running()) {
      return;
    }
    const unread = host.transcript.pending().filter((entry) => !entry.command);
    host.transcript.pending.set([]);
    if (unread.length > 0) {
      host.restore(unread.map((entry) => entry.text).join('\n'));
    }
  }

  /** Types the message into the agent, or starts a stopped agent again with it. */
  private async deliver(terminalId: string, text: string, now: boolean): Promise<void> {
    const resume = this.host.resume();
    if (this.host.running() || !resume) {
      const taskId = this.host.taskId();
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
}
