import { inject, Injectable, signal } from '@angular/core';
import { Service as WorkflowsService, type TaskMove } from '@backend/features/workflows';
import { ToastStore } from '@core/notifications/toast-store';

/** What happened to the task on screen, oldest first. */
@Injectable()
export class TaskMoves {
  private readonly toasts = inject(ToastStore);

  readonly moves = signal<TaskMove[]>([]);
  /** Whether those of this task were never read yet. */
  readonly pending = signal(true);
  private taskId = '';
  /** Counts the readings, so a slow one never replaces a newer one. */
  private readings = 0;

  async read(taskId: string): Promise<void> {
    const reading = ++this.readings;
    if (taskId !== this.taskId) {
      // Those of the task before tell nothing of this one.
      this.taskId = taskId;
      this.moves.set([]);
      this.pending.set(true);
    }
    try {
      const moves = await WorkflowsService.Moves(taskId);
      if (reading === this.readings) {
        this.moves.set(moves ?? []);
      }
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      if (reading === this.readings) {
        this.pending.set(false);
      }
    }
  }
}
