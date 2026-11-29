import { Component, effect, inject, signal } from '@angular/core';
import type { AgentSession, AgentSessionChangedEvent } from '@backend/domain';
import { Service as SessionsService } from '@backend/features/sessions';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { EmptyState } from '@shared/empty-state';
import { SessionActions } from './session-actions';
import { SessionHistoryItem } from './session-history-item';

/** The runs of the agents of the task on screen, newest first, with their actions. */
@Component({
  selector: 'app-session-history',
  imports: [SessionHistoryItem, EmptyState],
  template: `
    @for (session of sessions(); track session.id) {
      <app-session-history-item
        [session]="session"
        [canShow]="actions.canShow(session)"
        (shown)="actions.show(session)"
        (stopped)="actions.stop(session)"
        (resumed)="actions.resume(session)"
        (transferred)="selection.sessionForTransfer.set(session)"
      />
    } @empty {
      <app-empty-state icon="history" title="No session yet" />
    }
  `,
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
  protected readonly sessions = signal<AgentSession[]>([]);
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
      this.sessions.set((await SessionsService.List(taskId)) ?? []);
    }
  }
}
