import { computed, effect, inject, Injectable, signal } from '@angular/core';
import type { DiffChangedEvent, FileChange, Task } from '@backend/domain';
import { Service as DiffsService, type ImageVersions } from '@backend/features/diffs';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { ComparisonBaseStore } from './comparison-base-store';
import { ProjectsStore } from './projects-store';
import { TasksStore } from './tasks-store';

/**
 * The changes of the task on screen: against a base branch for review, and
 * staged or unstaged for committing. The backend watches its worktree while
 * it is on screen.
 */
@Injectable({ providedIn: 'root' })
export class WorktreeChangesStore {
  private readonly tasks = inject(TasksStore);
  private readonly projects = inject(ProjectsStore);
  private readonly comparisonBases = inject(ComparisonBaseStore);

  /** The base branch of the project, which the task compares with by default. */
  readonly defaultBaseBranch = computed(() => {
    const task = this.tasks.selectedTask();
    return task ? (this.projects.find(task.projectId)?.baseBranch ?? '') : '';
  });
  /** The branch the task on screen compares with: the one chosen, else the default. */
  readonly baseBranch = computed(
    () =>
      this.comparisonBases.chosenFor(this.tasks.selectedTask()?.id ?? '') ||
      this.defaultBaseBranch(),
  );
  readonly againstBase = signal<FileChange[]>([]);
  readonly staged = signal<FileChange[]>([]);
  readonly unstaged = signal<FileChange[]>([]);
  /** The edits inside the submodules are left out of these changes. */
  readonly hidesSubmoduleEdits = signal(false);
  readonly loading = signal(false);
  readonly error = signal('');
  private watchedTaskId = '';
  /** Counts the readings, so that a slow one never replaces a later one. */
  private refreshCount = 0;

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

  /** Compares the task on screen with another branch. */
  chooseBaseBranch(branch: string): void {
    const task = this.tasks.selectedTask();
    if (!task || branch === this.baseBranch()) {
      return;
    }
    const choice = branch === this.defaultBaseBranch() ? '' : branch;
    const chosen = this.comparisonBases.choose(task.id, choice);
    this.againstBase.set([]);
    void this.refresh();
    void chosen.then(() => {
      // Not kept: what is compared goes back too.
      if (this.comparisonBases.chosenFor(task.id) !== choice) {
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
    const count = ++this.refreshCount;
    this.loading.set(true);
    await this.comparisonBases.loaded;
    // A base branch deleted since leaves the staged and unstaged changes readable.
    const [againstBase, staged, unstaged, hidesSubmoduleEdits] = await Promise.allSettled([
      DiffsService.AgainstBase(task.worktreePath, this.baseBranch()),
      DiffsService.Staged(task.worktreePath),
      DiffsService.Unstaged(task.worktreePath),
      DiffsService.HidesSubmoduleEdits(task.worktreePath),
    ]);
    if (count !== this.refreshCount) {
      return;
    }
    if (againstBase.status === 'fulfilled') {
      this.againstBase.set(againstBase.value ?? []);
    }
    if (staged.status === 'fulfilled') {
      this.staged.set(staged.value ?? []);
    }
    if (unstaged.status === 'fulfilled') {
      this.unstaged.set(unstaged.value ?? []);
    }
    if (hidesSubmoduleEdits.status === 'fulfilled') {
      this.hidesSubmoduleEdits.set(hidesSubmoduleEdits.value);
    }
    const failed = [againstBase, staged, unstaged].find((result) => result.status === 'rejected');
    this.error.set(failed ? readFailure(failed.reason).message : '');
    this.loading.set(false);
  }

  /** Reads a changed image of the task on screen, before and after its staged or unstaged change. */
  async imageVersions(change: FileChange, staged: boolean): Promise<ImageVersions> {
    const worktreePath = this.tasks.selectedTask()?.worktreePath;
    if (!inDesktopHost() || !worktreePath) {
      return { before: '', after: '' };
    }
    return DiffsService.ImageVersions(worktreePath, change.path, change.previousPath, staged);
  }

  /** Reads a changed image of the task on screen, where it left the base branch and now. */
  async imageVersionsAgainstBase(change: FileChange): Promise<ImageVersions> {
    const task = this.tasks.selectedTask();
    const project = task ? this.projects.find(task.projectId) : undefined;
    if (!inDesktopHost() || !task?.worktreePath || !project) {
      return { before: '', after: '' };
    }
    return DiffsService.ImageVersionsAgainstBase(
      task.worktreePath,
      this.baseBranch(),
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
    // What is still being read is of the task that left the screen.
    this.refreshCount++;
    this.loading.set(false);
    this.againstBase.set([]);
    this.staged.set([]);
    this.unstaged.set([]);
    this.hidesSubmoduleEdits.set(false);
    if (task && inDesktopHost()) {
      void DiffsService.Watch(task.id, task.worktreePath);
      void this.refresh();
    }
  }
}
