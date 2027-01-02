import { inject, Injectable, signal } from '@angular/core';
import type { Task } from '@backend/domain';
import { InstructionsStore } from './instructions-store';

/**
 * The messages the user writes to the agents from the details of their tasks.
 * Each stays with its task until its agent got it, or until the window closes.
 */
@Injectable({ providedIn: 'root' })
export class TaskMessages {
  private readonly instructions = inject(InstructionsStore);
  private readonly drafts = signal<ReadonlyMap<string, string>>(new Map());
  private readonly sending = signal<ReadonlySet<string>>(new Set());

  draftOf(taskId: string): string {
    return this.drafts().get(taskId) ?? '';
  }

  write(taskId: string, draft: string): void {
    this.drafts.update((drafts) => new Map(drafts).set(taskId, draft));
  }

  isSending(taskId: string): boolean {
    return this.sending().has(taskId);
  }

  /** Sends what is written to the agent of a task, resumed if need be. */
  async send(task: Task): Promise<void> {
    const draft = this.draftOf(task.id);
    if (!draft.trim() || this.isSending(task.id)) {
      return;
    }
    this.sending.update((sending) => new Set(sending).add(task.id));
    const missed = await this.instructions.send([task], draft.trim());
    this.sending.update((sending) => new Set([...sending].filter((id) => id !== task.id)));
    // What was written meanwhile stays.
    if (missed.length === 0 && this.draftOf(task.id) === draft) {
      this.write(task.id, '');
    }
  }
}
