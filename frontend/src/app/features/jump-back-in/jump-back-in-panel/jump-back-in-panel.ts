import { Component, computed, inject, signal } from '@angular/core';
import type { Task } from '@backend/domain';
import { AgentsStore } from '@core/workspace/agents-store';
import { BotsStore } from '@core/workspace/bots-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { ToastStore } from '@core/notifications/toast-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { DialogFrame } from '@shared/dialog-frame/dialog-frame';
import { I18nStore } from '@shared/i18n/i18n-store';
import { TranslatePipe } from '@shared/i18n/translate-pipe';
import { ProjectAvatar } from '@shared/project-avatar/project-avatar';
import { timeSince } from '@shared/time-since';
import { recentTasks } from '../jump-back-in';
import { JumpBackInStore } from '../jump-back-in-store';
import { ShortcutPopupTrigger } from '@shared/shortcut-popup-trigger';

/** The latest tasks, offered to resume after a long time away. */
@Component({
  selector: 'app-jump-back-in-panel',
  imports: [TranslatePipe, DialogFrame, ProjectAvatar, ShortcutPopupTrigger],
  templateUrl: './jump-back-in-panel.html',
  styleUrl: './jump-back-in-panel.css',
})
export class JumpBackInPanel {
  protected readonly store = inject(JumpBackInStore);
  protected readonly projects = inject(ProjectsStore);
  protected readonly agents = inject(AgentsStore);
  private readonly tasks = inject(TasksStore);
  private readonly bots = inject(BotsStore);
  private readonly actions = inject(WorkspaceActions);
  private readonly i18n = inject(I18nStore);
  private readonly toasts = inject(ToastStore);

  protected readonly recent = computed(() =>
    recentTasks(this.tasks.tasks(), (taskId) => this.bots.botOfTask(taskId) !== undefined),
  );

  /** The tasks the user unticked; every other task offered is resumed. */
  private readonly unselected = signal<ReadonlySet<string>>(new Set());
  protected readonly selected = computed(() =>
    this.recent().filter((task) => !this.unselected().has(task.id)),
  );

  protected isSelected(task: Task): boolean {
    return !this.unselected().has(task.id);
  }

  protected toggle(task: Task, selected: boolean): void {
    const unselected = new Set(this.unselected());
    if (selected) {
      unselected.delete(task.id);
    } else {
      unselected.add(task.id);
    }
    this.unselected.set(unselected);
  }

  protected since(task: Task): string {
    return timeSince(task.updatedAt, this.i18n.language());
  }

  /**
   * Opens the first task ticked and resumes the agent of each, one after the
   * other: a costly resume asks first, and only one question shows at a time.
   * A running agent goes on as it is.
   */
  protected async resumeSelected(): Promise<void> {
    const tasks = this.selected();
    this.store.close();
    await this.actions.jumpTo(tasks[0]);
    for (const task of tasks) {
      try {
        await this.tasks.resume(task.id);
      } catch (error) {
        this.toasts.showFailure(error);
      }
    }
  }
}
