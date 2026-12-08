import { Injectable, inject } from '@angular/core';
import { PanelsStore } from '@core/workspace/panels-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { ScriptRunner } from '@features/scripts/script-runner';

/** What a notification points at: a task, a script run or a pull request. */
export interface NotificationTargetReference {
  taskId?: string;
  terminalId?: string;
  pullRequestUrl?: string;
}

/**
 * Goes where a notification points, from the system or from the history of
 * the bell.
 */
@Injectable({ providedIn: 'root' })
export class NotificationTarget {
  private readonly panels = inject(PanelsStore);
  private readonly tasks = inject(TasksStore);
  private readonly actions = inject(WorkspaceActions);
  private readonly scriptRunner = inject(ScriptRunner);

  open(target: NotificationTargetReference): void {
    if (target.pullRequestUrl) {
      this.panels.openBoard();
      return;
    }
    if (target.terminalId) {
      this.scriptRunner.showRun(target.taskId ?? '', target.terminalId, 'Script');
      return;
    }
    const task = this.tasks.tasks().find((candidate) => candidate.id === target.taskId);
    if (task) {
      void this.actions.jumpTo(task);
    }
  }
}
