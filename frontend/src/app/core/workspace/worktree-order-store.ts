import { Injectable, inject, signal } from '@angular/core';
import { TaskKind, type Task } from '@backend/domain';
import { ToastStore } from '@core/notifications/toast-store';
import { moveNextTo, type DropPlace } from './bot-order';
import { TasksStore } from './tasks-store';

/** Puts the worktrees of a project in the order the user drags them to. */
@Injectable({ providedIn: 'root' })
export class WorktreeOrderStore {
  private readonly tasks = inject(TasksStore);
  private readonly toasts = inject(ToastStore);
  /** The worktree being dragged to a new place. */
  readonly dragging = signal<Task | undefined>(undefined);

  /** The worktree an offset away in the same project, if any. */
  neighbor(task: Task, offset: number): Task | undefined {
    const worktrees = this.worktreesOf(task.projectId);
    return worktrees[worktrees.findIndex((candidate) => candidate.id === task.id) + offset];
  }

  /** Drops a worktree next to another one of its project. */
  async drop(dragged: Task, target: Task, place: DropPlace): Promise<void> {
    if (dragged.id === target.id || dragged.projectId !== target.projectId) {
      return;
    }
    const taskIds = this.worktreesOf(target.projectId).map((task) => task.id);
    try {
      await this.tasks.reorder(moveNextTo(taskIds, dragged.id, target.id, place));
    } catch (error) {
      this.toasts.showFailure(error);
      await this.tasks.refresh();
    }
  }

  private worktreesOf(projectId: string): Task[] {
    return this.tasks.forProject(projectId).filter((task) => task.kind !== TaskKind.TaskKindMain);
  }
}
