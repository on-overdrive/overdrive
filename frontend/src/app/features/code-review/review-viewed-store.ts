import { Injectable, computed, effect, inject, signal } from '@angular/core';
import { TasksStore } from '@core/workspace/tasks-store';
import { WorktreeChangesStore } from '@core/workspace/worktree-changes-store';
import { diffFingerprint, isFolded, type FoldChoice } from './review-viewed';

const VIEWED_STORAGE_KEY = 'overdrive.review.viewed';

/** The files marked as viewed, by task then by path, with the diff that was read. */
type ViewedFiles = Record<string, Record<string, string>>;

/**
 * The files of the review the user marked as viewed, which fold away. A
 * file whose changes moved since shows again, as on a pull request. It also
 * keeps the files folded or unfolded by hand, which stay so when the review
 * shows them again.
 */
@Injectable({ providedIn: 'root' })
export class ReviewViewedStore {
  private readonly tasks = inject(TasksStore);
  private readonly changes = inject(WorktreeChangesStore);
  private readonly marked = signal<ViewedFiles>(readViewed());
  private readonly taskId = computed(() => this.tasks.selectedTask()?.id ?? '');
  /** The fold choices, by task then by path, for this session. */
  private readonly foldChoices = signal<Record<string, Record<string, FoldChoice>>>({});

  /** The paths of the task on screen viewed in their current version. */
  readonly viewedPaths = computed(() => {
    const marked = this.marked()[this.taskId()] ?? {};
    return new Set(
      this.changes
        .againstBase()
        .filter((change) => marked[change.path] === diffFingerprint(change))
        .map((change) => change.path),
    );
  });

  constructor() {
    effect(() => {
      try {
        localStorage.setItem(VIEWED_STORAGE_KEY, JSON.stringify(this.marked()));
      } catch {
        // The marks last until the window closes.
      }
    });
  }

  isViewed(path: string): boolean {
    return this.viewedPaths().has(path);
  }

  /** Whether a file shows folded, by choice or because it was viewed. */
  isCollapsed(path: string): boolean {
    return isFolded(this.foldChoices()[this.taskId()]?.[path], this.isViewed(path));
  }

  /** Folds or unfolds a file, until it is marked, unmarked or changes. */
  setCollapsed(path: string, collapsed: boolean): void {
    const taskId = this.taskId();
    const choice: FoldChoice = { collapsed, viewed: this.isViewed(path) };
    this.foldChoices.update((choices) => ({
      ...choices,
      [taskId]: { ...choices[taskId], [path]: choice },
    }));
  }

  /** Marks a file as viewed, which folds it, or unmarks it, which unfolds it. */
  toggle(path: string): void {
    const taskId = this.taskId();
    const change = this.changes.againstBase().find((candidate) => candidate.path === path);
    if (!taskId || !change) {
      return;
    }
    const viewed = !this.isViewed(path);
    this.marked.update((marked) => {
      // Marks of files no longer changed are dropped along the way.
      const current = Object.fromEntries(
        Object.entries(marked[taskId] ?? {}).filter(([markedPath]) =>
          this.changes.againstBase().some((candidate) => candidate.path === markedPath),
        ),
      );
      if (viewed) {
        current[path] = diffFingerprint(change);
      } else {
        delete current[path];
      }
      return { ...marked, [taskId]: current };
    });
    // Marking or unmarking decides the fold anew.
    this.foldChoices.update((choices) => {
      const kept = Object.entries(choices[taskId] ?? {}).filter(([chosen]) => chosen !== path);
      return { ...choices, [taskId]: Object.fromEntries(kept) };
    });
  }
}

function readViewed(): ViewedFiles {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(VIEWED_STORAGE_KEY) ?? '{}');
    return stored && typeof stored === 'object' ? (stored as ViewedFiles) : {};
  } catch {
    return {};
  }
}
