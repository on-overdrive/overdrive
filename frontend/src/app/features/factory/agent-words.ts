import { DestroyRef, inject, Injectable, signal } from '@angular/core';
import { Service as ConversationsService } from '@backend/features/conversations';
import { Service as WorkflowsService } from '@backend/features/workflows';
import { inDesktopHost } from '@core/runtime/desktop-host';

/** How often what the agent said is read: no event tells it. */
const READING_INTERVAL_MILLISECONDS = 2000;

/** What the agent of the task on screen last said, and whether it can be answered from there. */
@Injectable()
export class AgentWords {
  /** Empty while the agent said nothing, or when it cannot be read. */
  readonly text = signal('');
  /** Whether the conversation of the agent can be read; undefined until it is known. */
  readonly readable = signal<boolean | undefined>(undefined);
  /** Whether a tool of the agent has not returned: if it waits then, it may ask for a permission. */
  readonly toolUnderWay = signal(false);
  /** Whether the agent takes messages from the factory; some only do in their terminal. */
  readonly answerable = signal(true);
  private taskId = '';
  private revision = '';

  constructor() {
    const timer = setInterval(() => void this.read(), READING_INTERVAL_MILLISECONDS);
    inject(DestroyRef).onDestroy(() => clearInterval(timer));
  }

  /** Reads the agent of a task, from now on. */
  async follow(taskId: string): Promise<void> {
    if (taskId !== this.taskId) {
      // What the agent of another task said tells nothing of this one.
      this.taskId = taskId;
      this.forget();
    }
    await Promise.all([this.read(), this.ask()]);
  }

  private forget(): void {
    this.revision = '';
    this.text.set('');
    this.readable.set(undefined);
    this.toolUnderWay.set(false);
    this.answerable.set(true);
  }

  private async read(): Promise<void> {
    const { taskId } = this;
    if (!taskId || !inDesktopHost()) {
      return;
    }
    try {
      const words = await ConversationsService.LastWords(taskId, this.revision);
      if (taskId !== this.taskId) {
        return;
      }
      this.readable.set(words.supported);
      if (words.changed) {
        this.revision = words.revision;
        this.text.set(words.text);
        this.toolUnderWay.set(words.toolUnderWay);
      }
    } catch {
      // Such as a transcript that is gone: the state of the task is told instead.
      if (taskId === this.taskId) {
        this.revision = '';
        this.text.set('');
        this.toolUnderWay.set(false);
        this.readable.set(false);
      }
    }
  }

  private async ask(): Promise<void> {
    const { taskId } = this;
    if (!taskId || !inDesktopHost()) {
      return;
    }
    try {
      const answerable = await WorkflowsService.TakesMessages(taskId);
      if (taskId === this.taskId) {
        this.answerable.set(answerable);
      }
    } catch {
      // The field stays: sending tells what is wrong.
    }
  }
}
