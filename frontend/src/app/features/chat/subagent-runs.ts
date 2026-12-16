import { Injectable, signal } from '@angular/core';
import { Service as ConversationsService, type SubagentRun } from '@backend/features/conversations';

/** The least time between two readings of the files of the subagents. */
const READ_INTERVAL_MILLISECONDS = 2000;

/** What the subagents of the agent of a chat run with, and which still work. */
@Injectable()
export class SubagentRuns {
  readonly runs = signal<SubagentRun[]>([]);
  private terminalId = '';
  private readAt = 0;

  /** Forgets the subagents of the agent shown before. */
  clear(): void {
    this.terminalId = '';
    this.readAt = 0;
    this.runs.set([]);
  }

  async read(taskId: string, terminalId: string): Promise<void> {
    const now = Date.now();
    if (terminalId === this.terminalId && now - this.readAt < READ_INTERVAL_MILLISECONDS) {
      return;
    }
    this.terminalId = terminalId;
    this.readAt = now;
    try {
      const runs = (await ConversationsService.SubagentRuns(taskId, terminalId)) ?? [];
      if (terminalId === this.terminalId) {
        this.runs.set(runs);
      }
    } catch {
      // They are read again at the next poll of the chat.
    }
  }
}
