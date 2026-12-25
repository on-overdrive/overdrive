import { Component, effect, inject, signal } from '@angular/core';
import type { AgentSessionChangedEvent } from '@backend/domain';
import { Service as SessionsService, type Conversation } from '@backend/features/sessions';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { EmptyState } from '@shared/empty-state/empty-state';
import { SessionActions } from '../session-actions';
import { SessionHistoryItem } from '../session-history-item/session-history-item';

/** The conversations of the task on screen, the latest used first, with their actions. */
@Component({
  selector: 'app-session-history',
  imports: [SessionHistoryItem, EmptyState],
  templateUrl: './session-history.html',
  styles: `
    :host {
      display: block;
      height: 100%;
      overflow-y: auto;
    }
  `,
})
export class SessionHistory {
  private readonly tasks = inject(TasksStore);
  protected readonly conversations = signal<Conversation[]>([]);
  protected readonly actions = inject(SessionActions);
  protected readonly selection = inject(SelectionStore);

  constructor() {
    effect(() => void this.load(this.tasks.selectedTask()?.id));
    onRuntimeEvent<AgentSessionChangedEvent>('session:changed', (event) => {
      if (event.taskId === this.tasks.selectedTask()?.id) {
        void this.load(event.taskId);
      }
    });
  }

  private async load(taskId: string | undefined): Promise<void> {
    if (taskId && inDesktopHost()) {
      const conversations = (await SessionsService.Conversations(taskId)) ?? [];
      // The user may have moved on to another task meanwhile.
      if (taskId === this.tasks.selectedTask()?.id) {
        this.conversations.set(conversations);
      }
    }
  }
}
