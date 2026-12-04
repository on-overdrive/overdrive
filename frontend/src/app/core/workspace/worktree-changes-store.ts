import { effect, inject, Injectable, signal } from '@angular/core';
import type { DiffChangedEvent, FileChange, Task } from '@backend/domain';
import { Service as DiffsService, type ImageVersions } from '@backend/features/diffs';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { ProjectsStore } from './projects-store';
import { TasksStore } from './tasks-store';

/**
 * The changes of the task on screen: against its base branch for review, and
 * staged or unstaged for committing. The backend watches its worktree while
 * it is on screen.
 */
@Injectable({ providedIn: 'root' })
export class WorktreeChangesStore {
  private readonly tasks = inject(TasksStore);
  private readonly projects = inject(ProjectsStore);

  readonly againstBase = signal<FileChange[]>([]);
  readonly staged = signal<FileChange[]>([]);
  readonly unstaged = signal<FileChange[]>([]);
  readonly loading = signal(false);
  readonly error = signal('');
  private watchedTaskId = '';

  constructor() {
    effect(() => {
      const task = this.tasks.selectedTask();
      const gitRepository = task ? this.projects.find(task.projectId)?.gitRepository : false;
      this.watch(task?.worktreePath && gitRepository ? task : undefined);
    });
    onRuntimeEvent<DiffChangedEvent>('diff:changed', (event) => {
      if (event.taskId === this.watchedTaskId) {
        void this.refresh();
      }
    });
  }

  async refresh(): Promise<void> {
    const task = this.tasks.selectedTask();
    const project = task ? this.projects.find(task.projectId) : undefined;
    if (!inDesktopHost() || !task?.worktreePath || !project) {
      return;
    }
    this.loading.set(true);
    try {
      const [againstBase, staged, unstaged] = await Promise.all([
        DiffsService.AgainstBase(task.worktreePath, project.baseBranch),
        DiffsService.Staged(task.worktreePath),
        DiffsService.Unstaged(task.worktreePath),
      ]);
      this.againstBase.set(againstBase ?? []);
      this.staged.set(staged ?? []);
      this.unstaged.set(unstaged ?? []);
      this.error.set('');
    } catch (error) {
      this.error.set(readFailure(error).message);
    } finally {
      this.loading.set(false);
    }
  }

  /** Reads a changed image of the task on screen, before and after its staged or unstaged change. */
  async imageVersions(change: FileChange, staged: boolean): Promise<ImageVersions> {
    const worktreePath = this.tasks.selectedTask()?.worktreePath;
    if (!inDesktopHost() || !worktreePath) {
      return { before: '', after: '' };
    }
    return DiffsService.ImageVersions(worktreePath, change.path, change.previousPath, staged);
  }

  /** Reads a changed image of the task on screen, where it left its base branch and now. */
  async imageVersionsAgainstBase(change: FileChange): Promise<ImageVersions> {
    const task = this.tasks.selectedTask();
    const project = task ? this.projects.find(task.projectId) : undefined;
    if (!inDesktopHost() || !task?.worktreePath || !project) {
      return { before: '', after: '' };
    }
    return DiffsService.ImageVersionsAgainstBase(
      task.worktreePath,
      project.baseBranch,
      change.path,
      change.previousPath,
    );
  }

  private watch(task: Task | undefined): void {
    if (task?.id === this.watchedTaskId) {
      return;
    }
    if (this.watchedTaskId && inDesktopHost()) {
      void DiffsService.Unwatch(this.watchedTaskId);
    }
    this.watchedTaskId = task?.id ?? '';
    this.againstBase.set([]);
    this.staged.set([]);
    this.unstaged.set([]);
    if (task && inDesktopHost()) {
      void DiffsService.Watch(task.id, task.worktreePath);
      void this.refresh();
    }
  }
}
