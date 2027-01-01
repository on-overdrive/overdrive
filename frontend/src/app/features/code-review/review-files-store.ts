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
import type { RevealedLine, ReviewSide } from '@shared/merge-editor/merge-editor';
import { ReviewViewedStore } from './review-viewed-store';

const LAYOUT_STORAGE_KEY = 'overdrive.review.layout';
const DIFF_STYLE_STORAGE_KEY = 'overdrive.review.diff-style';

/** One file at a time, or every file one under the other. */
export type ReviewLayout = 'file' | 'continuous';

/** The base beside the worktree, or both in one column. */
export type DiffStyle = 'split' | 'unified';

/** What the review knows of a file it read. */
export interface LoadedFile {
  versions?: TextVersions;
  error?: string;
  /** The file changed on disk while the user edited it. */
  changedOnDisk?: boolean;
}

/** The editor keeps its lines with \n, the disk may have \r\n. */
function sameText(first: string, second: string): boolean {
  return first.replace(/\r\n?/g, '\n') === second.replace(/\r\n?/g, '\n');
}

/**
 * The files under review in the task on screen: the two versions of those
 * read so far, only read once shown, the edits not saved yet, kept for each
 * task, and the line to show.
 */
@Injectable({ providedIn: 'root' })
export class ReviewFilesStore {
  private readonly tasks = inject(TasksStore);
  private readonly projects = inject(ProjectsStore);
  private readonly changes = inject(WorktreeChangesStore);
  private readonly toasts = inject(ToastStore);
  private readonly viewed = inject(ReviewViewedStore);

  readonly layout = signal<ReviewLayout>(readLayout());
  readonly diffStyle = signal<DiffStyle>(readDiffStyle());
  readonly selectedPath = signal('');
  readonly revealed = signal<(RevealedLine & { path: string }) | undefined>(undefined);
  /** The files read, by path, for the task on screen. */
  readonly loaded = signal<Record<string, LoadedFile>>({});
  readonly savingPaths = signal<ReadonlySet<string>>(new Set());
  /** Asks the editor of a file to open its search. */
  readonly searchRequest = signal<{ path: string; count: number }>({ path: '', count: 0 });
  /** Unsaved texts, by task then by path. */
  private readonly edits = signal<Record<string, Record<string, string>>>({});
  /** The paths asked for, read again whenever the worktree changes. */
  private readonly wanted = new Set<string>();
  private readonly loadCounts = new Map<string, number>();

  private readonly taskId = computed(() => this.tasks.selectedTask()?.id ?? '');
  readonly selectedChange = computed(() => this.changeOf(this.selectedPath()));
  readonly unsavedPaths = computed(() => new Set(Object.keys(this.edits()[this.taskId()] ?? {})));

  constructor() {
    effect(() => {
      this.taskId();
      untracked(() => {
        this.wanted.clear();
        this.loaded.set({});
        this.select('');
      });
    });
    // The files read are read again whenever the worktree changes on disk.
    effect(() => {
      const changes = this.changes.againstBase();
      untracked(() => {
        for (const path of [...this.wanted]) {
          const change = changes.find((candidate) => candidate.path === path);
          if (change) {
            void this.load(change);
          } else {
            this.wanted.delete(path);
          }
        }
      });
    });
    effect(() => {
      try {
        localStorage.setItem(LAYOUT_STORAGE_KEY, this.layout());
        localStorage.setItem(DIFF_STYLE_STORAGE_KEY, this.diffStyle());
      } catch {
        // The choice lasts until the window closes.
      }
    });
  }

  changeOf(path: string): FileChange | undefined {
    return this.changes.againstBase().find((change) => change.path === path);
  }

  select(path: string): void {
    if (path === this.selectedPath()) {
      return;
    }
    this.selectedPath.set(path);
    this.revealed.set(undefined);
  }

  /** Selects a file and brings one of its lines into view. */
  reveal(path: string, side: ReviewSide, line: number): void {
    this.select(path);
    // The line must show, even in a file folded as viewed.
    this.viewed.setCollapsed(path, false);
    this.revealed.update((revealed) => ({ path, side, line, count: (revealed?.count ?? 0) + 1 }));
  }

  /** Opens the search of the selected file, else of the first one. */
  search(): void {
    const path = this.selectedPath() || this.changes.againstBase()[0]?.path || '';
    this.select(path);
    this.searchRequest.update((request) => ({ path, count: request.count + 1 }));
  }

  /** Reads the two versions of a file, once, when it is first shown. */
  want(path: string): void {
    if (this.wanted.has(path)) {
      return;
    }
    this.wanted.add(path);
    const change = this.changeOf(path);
    if (change) {
      void this.load(change);
    }
  }

  /** The text of the right side: the unsaved edit, else the worktree. */
  currentOf(path: string): string {
    return this.edits()[this.taskId()]?.[path] ?? this.loaded()[path]?.versions?.current ?? '';
  }

  isDirty(path: string): boolean {
    return this.unsavedPaths().has(path);
  }

  edit(path: string, text: string): void {
    const taskId = this.taskId();
    const saved = this.loaded()[path]?.versions?.current ?? '';
    this.edits.update((edits) => {
      const { [path]: _, ...others } = edits[taskId] ?? {};
      return { ...edits, [taskId]: sameText(text, saved) ? others : { ...others, [path]: text } };
    });
  }

  discard(path: string): void {
    this.edit(path, this.loaded()[path]?.versions?.current ?? '');
    this.patch(path, { changedOnDisk: false });
  }

  async save(path: string): Promise<void> {
    const task = this.tasks.selectedTask();
    const text = this.currentOf(path);
    const loaded = this.loaded()[path]?.versions?.current ?? '';
    const saving = this.savingPaths();
    if (!task?.worktreePath || !this.isDirty(path) || saving.has(path) || !inDesktopHost()) {
      return;
    }
    this.savingPaths.set(new Set([...saving, path]));
    try {
      await CodeReviewService.SaveFile(task.worktreePath, path, text, loaded);
      if (task.id === this.taskId()) {
        const versions = this.loaded()[path]?.versions;
        this.patch(path, {
          versions: versions && { ...versions, current: text },
          changedOnDisk: false,
        });
      }
      this.edits.update((edits) => {
        const { [path]: _, ...others } = edits[task.id] ?? {};
        return { ...edits, [task.id]: others };
      });
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.savingPaths.update((paths) => new Set([...paths].filter((other) => other !== path)));
    }
  }

  private patch(path: string, changes: Partial<LoadedFile>): void {
    this.loaded.update((loaded) => ({ ...loaded, [path]: { ...loaded[path], ...changes } }));
  }

  private async load(change: FileChange): Promise<void> {
    const task = this.tasks.selectedTask();
    const project = task ? this.projects.find(task.projectId) : undefined;
    if (!inDesktopHost() || !task?.worktreePath || !project || change.binary) {
      return;
    }
    const count = (this.loadCounts.get(change.path) ?? 0) + 1;
    this.loadCounts.set(change.path, count);
    try {
      const versions = await DiffsService.TextVersionsAgainstBase(
        task.worktreePath,
        this.changes.baseBranch(),
        change.path,
        change.previousPath,
      );
      if (count !== this.loadCounts.get(change.path) || task.id !== this.taskId()) {
        return;
      }
      const previous = this.loaded()[change.path]?.versions;
      if (
        previous &&
        previous.base === versions.base &&
        previous.current === versions.current &&
        previous.unreadable === versions.unreadable
      ) {
        return;
      }
      const changedOnDisk =
        this.isDirty(change.path) && !!previous && !sameText(previous.current, versions.current);
      this.patch(change.path, { versions, error: undefined, changedOnDisk });
    } catch (error) {
      if (count === this.loadCounts.get(change.path)) {
        this.patch(change.path, { error: readFailure(error).message });
      }
    }
  }
}

function readDiffStyle(): DiffStyle {
  try {
    return localStorage.getItem(DIFF_STYLE_STORAGE_KEY) === 'unified' ? 'unified' : 'split';
  } catch {
    return 'split';
  }
}

function readLayout(): ReviewLayout {
  try {
    return localStorage.getItem(LAYOUT_STORAGE_KEY) === 'continuous' ? 'continuous' : 'file';
  } catch {
    return 'file';
  }
}
