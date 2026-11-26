import { Component, computed, inject, input, signal } from '@angular/core';
import type { Project } from '@backend/domain';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { TaskListItem } from '@features/tasks/task-list-item';
import { ProjectHeader } from './project-header';

/** A project and its tasks in the sidebar. */
@Component({
  selector: 'app-project-group',
  imports: [ProjectHeader, TaskListItem],
  template: `
    <app-project-header
      [project]="project()"
      [expanded]="expanded()"
      [taskCount]="tasks().length"
      (toggled)="expanded.set(!expanded())"
      (newTask)="selection.openNewTask(project().id)"
    />
    @if (expanded()) {
      <ul>
        @for (task of tasks(); track task.id) {
          <li>
            <app-task-list-item
              [task]="task"
              [selected]="task.id === selection.taskId()"
              (chosen)="selection.select(task.id)"
            />
          </li>
        } @empty {
          <li class="empty">
            <button
              type="button"
              class="button ghost small"
              (click)="selection.openNewTask(project().id)"
            >
              Start a first task
            </button>
          </li>
        }
      </ul>
    }
  `,
  styles: `
    :host {
      display: block;
      margin-bottom: var(--space-4);
    }
    ul {
      margin: 0;
      padding: 0 var(--space-3);
      list-style: none;
    }
    .empty {
      padding: var(--space-2) var(--space-4);
    }
  `,
})
export class ProjectGroup {
  readonly project = input.required<Project>();
  protected readonly selection = inject(SelectionStore);
  private readonly tasksStore = inject(TasksStore);
  protected readonly expanded = signal(true);
  protected readonly tasks = computed(() =>
    this.tasksStore.tasks().filter((task) => task.projectId === this.project().id),
  );
}
