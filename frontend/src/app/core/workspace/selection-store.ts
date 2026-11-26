import { Injectable, signal } from '@angular/core';

/** The task on screen; empty when none is selected. */
@Injectable({ providedIn: 'root' })
export class SelectionStore {
  readonly taskId = signal('');
  /** The project a new task is created in. */
  readonly projectIdForNewTask = signal<string | undefined>(undefined);

  select(taskId: string): void {
    this.taskId.set(taskId);
  }

  openNewTask(projectId: string): void {
    this.projectIdForNewTask.set(projectId);
  }

  closeNewTask(): void {
    this.projectIdForNewTask.set(undefined);
  }
}
