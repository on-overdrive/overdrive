import { Component, inject } from '@angular/core';
import { ProjectsStore } from '@core/workspace/projects-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorkspaceActions } from '@features/projects/workspace-actions';
import { TaskView } from '@features/task-view/task-view';
import { EmptyState } from '@shared/empty-state';
import { KeyboardHint } from '@shared/keyboard-hint';

/** The center of the window: the selected task, or what to do next. */
@Component({
  selector: 'app-main-area',
  imports: [TaskView, EmptyState, KeyboardHint],
  template: `
    @if (tasks.selectedTask(); as task) {
      <!-- One view per task: its terminals belong to it alone. -->
      @for (taskId of [task.id]; track taskId) {
        <app-task-view [task]="task" />
      }
    } @else if (projects.projects().length > 0) {
      <app-empty-state
        icon="terminal"
        title="Pick a task or start one"
        description="Each task runs an agent in its own worktree and branch."
      >
        <button
          type="button"
          class="button primary"
          (click)="actions.newTask(projects.projects()[0])"
        >
          New task <app-keyboard-hint shortcut="Mod+N" />
        </button>
      </app-empty-state>
    } @else {
      <app-empty-state
        icon="folder"
        title="Welcome to overdrive"
        description="Add a git repository from the sidebar, then start tasks: each one runs an agent in its own worktree."
      />
    }
  `,
  styles: `
    :host {
      display: block;
      min-width: 0;
      min-height: 0;
      background: var(--color-background);
    }
  `,
})
export class MainArea {
  protected readonly tasks = inject(TasksStore);
  protected readonly projects = inject(ProjectsStore);
  protected readonly selection = inject(SelectionStore);
  protected readonly actions = inject(WorkspaceActions);
}
