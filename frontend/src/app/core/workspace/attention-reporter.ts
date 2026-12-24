import { computed, effect, inject, Injectable, signal, untracked } from '@angular/core';
import { Service as NotificationsService } from '@backend/features/notifications';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { BotsStore } from './bots-store';
import { SelectionStore } from './selection-store';
import { TasksStore } from './tasks-store';

/**
 * Tells the backend which task is on screen and whether the window has the
 * focus, so it does not notify about what the user already sees.
 */
@Injectable({ providedIn: 'root' })
export class AttentionReporter {
  private readonly selection = inject(SelectionStore);
  private readonly tasks = inject(TasksStore);
  private readonly bots = inject(BotsStore);
  private readonly windowFocused = signal(document.hasFocus());
  /** The selected task, or that of the bot shown in its place. */
  private readonly taskOnScreen = computed(() => {
    const bot = this.bots.enabled() ? this.bots.find(this.selection.botId()) : undefined;
    return bot?.taskId ?? this.selection.taskId();
  });

  constructor() {
    window.addEventListener('focus', () => this.windowFocused.set(true));
    window.addEventListener('blur', () => this.windowFocused.set(false));

    effect(() => {
      const taskId = this.taskOnScreen();
      const focused = this.windowFocused();
      if (inDesktopHost()) {
        void NotificationsService.SetAttention(taskId, focused);
      }
    });

    effect(() => {
      const task = this.tasks.selectedTask();
      if (task && this.windowFocused()) {
        untracked(() => this.tasks.acknowledge(task.id, task.status));
      }
    });

    effect(() => {
      const bot = this.bots.find(this.selection.botId());
      if (bot && this.windowFocused()) {
        const status = this.bots.statusOf(bot);
        untracked(() => this.tasks.acknowledge(bot.taskId, status));
      }
    });

    // A finished turn keeps its check while the task is on screen, and is
    // cleared once the user moves on.
    let shownTaskId = '';
    effect(() => {
      const taskId = this.selection.taskId();
      if (shownTaskId && shownTaskId !== taskId) {
        this.tasks.markSeen(shownTaskId);
      }
      shownTaskId = taskId;
    });
  }
}
