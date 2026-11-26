import { Component, computed, inject, input } from '@angular/core';
import { TaskStatus, type Task } from '@backend/domain';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { taskStatusLabel } from '@features/tasks/task-status-label';
import { Icon } from '@shared/icon';
import { IconButton } from '@shared/icon-button';
import { StatusDot } from '@shared/status-dot';
import { ContextUsage } from './context-usage';
import { TaskTitleEditor } from './task-title-editor';

/** The title row of the task on screen, with its agent controls. */
@Component({
  selector: 'app-task-header',
  imports: [StatusDot, Icon, IconButton, TaskTitleEditor, ContextUsage],
  templateUrl: './task-header.html',
  styleUrl: './task-header.css',
})
export class TaskHeader {
  readonly task = input.required<Task>();
  protected readonly agents = inject(AgentsStore);
  private readonly tasks = inject(TasksStore);
  private readonly toasts = inject(ToastStore);
  protected readonly selection = inject(SelectionStore);

  protected readonly statusLabel = computed(() => taskStatusLabel(this.task().status));
  protected readonly agentActive = computed(() =>
    [
      TaskStatus.TaskStatusRunning,
      TaskStatus.TaskStatusWaitingForInput,
      TaskStatus.TaskStatusCompleted,
    ].includes(this.task().status),
  );

  protected async stop(): Promise<void> {
    try {
      await this.tasks.stop(this.task().id);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  protected async rename(title: string): Promise<void> {
    try {
      await this.tasks.rename(this.task().id, title);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
