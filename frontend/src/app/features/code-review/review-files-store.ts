import { Injectable, computed, effect, inject, signal, untracked } from '@angular/core';
import type { FileChange } from '@backend/domain';
import { Service as CodeReviewService } from '@backend/features/codereview';
import { Service as DiffsService, type TextVersions } from '@backend/features/diffs';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { readFailure } from '@core/runtime/failure';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import type { RevealedLine, ReviewSide } from '@shared/merge-editor';

/**
 * The file under review in the task on screen: its two versions, the edits
 * the user has not saved yet, kept for each task, and the line to show.
 */
@Injectable({ providedIn: 'root' })
export class ReviewFilesStore {
  private readonly tasks = inject(TasksStore);
  private readonly projects = inject(ProjectsStore);
  private readonly changes = inject(WorktreeChangesStore);
  private readonly toasts = inject(ToastStore);

  readonly selectedPath = signal('');
  readonly versions = signal<TextVersions | undefined>(undefined);
  readonly error = signal('');
  readonly saving = signal(false);
  /** The file changed on disk while the user edited it. */
  readonly changedOnDisk = signal(false);
  readonly revealed = signal<RevealedLine | undefined>(undefined);
  /** Unsaved texts, by task then by path. */
  private readonly edits = signal<Record<string, Record<string, string>>>({});
  private loadCount = 0;

  private readonly taskId = computed(() => this.tasks.selectedTask()?.id ?? '');
  readonly selectedChange = computed(() =>
    this.changes.againstBase().find((change) => change.path === this.selectedPath()),
  );
  readonly unsavedPaths = computed(() => new Set(Object.keys(this.edits()[this.taskId()] ?? {})));
  readonly dirty = computed(() => this.unsavedPaths().has(this.selectedPath()));
  /** The text of the right side: the unsaved edit, else the worktree. */
  readonly current = computed(
    () => this.edits()[this.taskId()]?.[this.selectedPath()] ?? this.versions()?.current ?? '',
  );

  constructor() {
    effect(() => {
      this.taskId();
      untracked(() => this.select(''));
    });
    // The changes are read again whenever the worktree changes on disk.
    effect(() => {
      const change = this.selectedChange();
      if (change) {
        untracked(() => void this.load(change));
      }
    });
  }

  select(path: string): void {
    if (path === this.selectedPath()) {
      return;
    }
    this.selectedPath.set(path);
    this.revealed.set(undefined);
    this.versions.set(undefined);
    this.changedOnDisk.set(false);
    this.error.set('');
  }

  /** Selects a file and brings one of its lines into view. */
  reveal(path: string, side: ReviewSide, line: number): void {
    this.select(path);
    this.revealed.update((revealed) => ({ side, line, count: (revealed?.count ?? 0) + 1 }));
  }

  edit(text: string): void {
    const [taskId, path] = [this.taskId(), this.selectedPath()];
    this.edits.update((edits) => {
      const { [path]: _, ...others } = edits[taskId] ?? {};
      const unchanged = text === this.versions()?.current;
      return { ...edits, [taskId]: unchanged ? others : { ...others, [path]: text } };
    });
  }

  discard(): void {
    this.edit(this.versions()?.current ?? '');
    this.changedOnDisk.set(false);
  }

  async save(): Promise<void> {
    const task = this.tasks.selectedTask();
    const [path, text] = [this.selectedPath(), this.current()];
    if (!task?.worktreePath || !this.dirty() || this.saving() || !inDesktopHost()) {
      return;
    }
    this.saving.set(true);
    try {
      await CodeReviewService.SaveFile(task.worktreePath, path, text);
      if (this.selectedPath() === path) {
        this.versions.update((versions) => versions && { ...versions, current: text });
        this.changedOnDisk.set(false);
      }
      this.edits.update((edits) => {
        const { [path]: _, ...others } = edits[task.id] ?? {};
        return { ...edits, [task.id]: others };
      });
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.saving.set(false);
    }
  }

  private async load(change: FileChange): Promise<void> {
    const task = this.tasks.selectedTask();
    const project = task ? this.projects.find(task.projectId) : undefined;
    if (!inDesktopHost() || !task?.worktreePath || !project || change.binary) {
      return;
    }
    const count = ++this.loadCount;
    try {
      const versions = await DiffsService.TextVersionsAgainstBase(
        task.worktreePath,
        project.baseBranch,
        change.path,
        change.previousPath,
      );
      if (count !== this.loadCount || change.path !== this.selectedPath()) {
        return;
      }
      const previous = this.versions();
      if (this.dirty() && previous && previous.current !== versions.current) {
        this.changedOnDisk.set(true);
      }
      this.versions.set(versions);
      this.error.set('');
    } catch (error) {
      if (count === this.loadCount) {
        this.error.set(readFailure(error).message);
      }
    }
  }
}
