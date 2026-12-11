import { Injectable, inject } from '@angular/core';
import { BotsStore } from '@core/workspace/bots-store';
import { PanelsStore } from '@core/workspace/panels-store';
import { SelectionStore } from '@core/workspace/selection-store';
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
  private readonly bots = inject(BotsStore);
  private readonly selection = inject(SelectionStore);

  open(target: NotificationTargetReference): void {
    if (target.pullRequestUrl) {
      this.panels.openBoard();
      return;
    }
    if (target.terminalId) {
      this.scriptRunner.showRun(target.taskId ?? '', target.terminalId, 'Script');
      return;
    }
    const bot = this.bots.bots().find((candidate) => candidate.taskId === target.taskId);
    if (bot) {
      this.selection.selectBot(bot.id);
      return;
    }
    const task = this.tasks.tasks().find((candidate) => candidate.id === target.taskId);
    if (task) {
      void this.actions.jumpTo(task);
    }
  }
}
