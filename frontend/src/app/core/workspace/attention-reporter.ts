import { effect, inject, Injectable, signal } from '@angular/core';
import { Service as NotificationsService } from '@backend/features/notifications';
import type { NotificationOpenedEvent } from '@backend/domain';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { SelectionStore } from './selection-store';
import { TasksStore } from './tasks-store';

/**
 * Tells the backend which task is on screen and whether the window has the
 * focus, so it does not notify about what the user already sees. Opening a
 * notification selects its task.
 */
@Injectable({ providedIn: 'root' })
export class AttentionReporter {
  private readonly selection = inject(SelectionStore);
  private readonly tasks = inject(TasksStore);
  private readonly windowFocused = signal(document.hasFocus());

  constructor() {
    window.addEventListener('focus', () => this.windowFocused.set(true));
    window.addEventListener('blur', () => this.windowFocused.set(false));

    effect(() => {
      const taskId = this.selection.taskId();
      const focused = this.windowFocused();
      if (inDesktopHost()) {
        void NotificationsService.SetAttention(taskId, focused);
      }
      if (taskId && focused) {
        this.tasks.markSeen(taskId);
      }
    });

    onRuntimeEvent<NotificationOpenedEvent>('notification:opened', (event) =>
      this.selection.select(event.taskId),
    );
  }
}
