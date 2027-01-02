import { Component, inject, input, output } from '@angular/core';
import type { Project, Task } from '@backend/domain';
import { ToastStore } from '@core/notifications/toast-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { WorktreeReorder } from '@features/projects/worktree-reorder';
import { MainWorkspaceItem } from '@features/tasks/main-workspace-item/main-workspace-item';
import { TaskListItem } from '@features/tasks/task-list-item/task-list-item';
import { IconButton } from '@shared/icon-button/icon-button';
import { ProjectAvatar } from '@shared/project-avatar/project-avatar';
import type { CompactProject } from '../compact-project';

/** A menu asked for on a workspace of the card. */
export interface WorkspaceMenuRequest {
  event: MouseEvent;
  project: Project;
  task: Task;
}

/** The rows of the full sidebar for one project, on a card beside the compact column. */
@Component({
  selector: 'app-compact-project-card',
  imports: [IconButton, ProjectAvatar, MainWorkspaceItem, TaskListItem, WorktreeReorder],
  templateUrl: './compact-project-card.html',
  styleUrl: './compact-project-card.css',
  host: { role: 'dialog', '[attr.aria-label]': 'entry().project.name' },
})
export class CompactProjectCard {
  readonly entry = input.required<CompactProject>();
  /** A worktree was chosen. */
  readonly chosen = output<string>();
  readonly mainChosen = output<Task>();
  readonly newTask = output<Project>();
  readonly menuRequested = output<WorkspaceMenuRequest>();
  protected readonly actions = inject(WorkspaceActions);
  protected readonly selection = inject(SelectionStore);
  private readonly tasks = inject(TasksStore);
  private readonly toasts = inject(ToastStore);

  protected async rename(taskId: string, title: string): Promise<void> {
    try {
      await this.tasks.rename(taskId, title);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
