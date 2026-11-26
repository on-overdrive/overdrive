import { Component, computed, inject, input, signal } from '@angular/core';
import { TaskKind, type Project, type Task } from '@backend/domain';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { MainWorkspaceItem } from '@features/tasks/main-workspace-item';
import { TaskListItem } from '@features/tasks/task-list-item';
import { Icon } from '@shared/icon';
import { ProjectHeader } from './project-header';
import { WorkspaceActions } from './workspace-actions';

/**
 * A project card in the sidebar: its main branch first, its worktrees below,
 * and a button for a new task. A right click opens the project menu.
 */
@Component({
  selector: 'app-project-group',
  imports: [ProjectHeader, MainWorkspaceItem, TaskListItem, Icon],
  templateUrl: './project-group.html',
  styleUrl: './project-group.css',
  host: { '(contextmenu)': 'openMenu($event)' },
})
export class ProjectGroup {
  readonly project = input.required<Project>();
  protected readonly selection = inject(SelectionStore);
  protected readonly actions = inject(WorkspaceActions);
  private readonly tasksStore = inject(TasksStore);
  private readonly contextMenu = inject(ContextMenuStore);
  protected readonly expanded = signal(true);

  protected readonly main = computed(() => this.tasksStore.mainOf(this.project().id));
  protected readonly worktrees = computed(() =>
    this.tasksStore
      .tasks()
      .filter(
        (task) => task.projectId === this.project().id && task.kind !== TaskKind.TaskKindMain,
      ),
  );

  protected openMenu(event: MouseEvent, task?: Task): void {
    this.contextMenu.openAt(event, this.actions.menuFor(this.project(), task));
  }

  protected openMenuBelow(event: MouseEvent): void {
    this.contextMenu.openBelow(event, this.actions.menuFor(this.project()));
  }
}
