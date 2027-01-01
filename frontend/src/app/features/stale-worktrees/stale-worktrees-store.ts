import { computed, DestroyRef, effect, inject, Injectable, signal, untracked } from '@angular/core';
import { UnpromptedDialogs } from '@core/dialogs/unprompted-dialogs';
import { ReviewsStore } from '@core/integrations/reviews-store';
import { ProjectsStore } from '@core/workspace/projects-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { staleTasks } from './stale-worktrees';

const DISMISSED_STORAGE_KEY = 'overdrive.staleWorktrees.dismissed';

/** How often the age of the merges is looked at again. */
const CLOCK_INTERVAL_MILLISECONDS = 10 * 60 * 1000;

/**
 * The worktrees merged more than a day ago, and the dialog offering to delete
 * them. It opens when a worktree becomes stale, once no other dialog is open;
 * one the user chose to keep is not offered again on its own.
 */
@Injectable({ providedIn: 'root' })
export class StaleWorktreesStore {
  private readonly tasks = inject(TasksStore);
  private readonly reviews = inject(ReviewsStore);
  private readonly projects = inject(ProjectsStore);
  private readonly unpromptedDialogs = inject(UnpromptedDialogs);

  private readonly now = signal(Date.now());
  /** Tasks the user chose to keep, kept on this computer. */
  private readonly dismissed = signal<ReadonlySet<string>>(readDismissed());

  readonly stale = computed(() =>
    staleTasks(
      this.tasks.tasks(),
      (taskId) => this.reviews.reviewOf(taskId),
      (projectId) => this.projects.find(projectId)?.baseBranch ?? '',
      this.now(),
    ),
  );
  private readonly staleIds = computed(() => new Set(this.stale().map((task) => task.id)));
  /** Whether the dialog of the stale worktrees shows. */
  readonly open = signal(false);

  constructor() {
    const clock = setInterval(() => this.now.set(Date.now()), CLOCK_INTERVAL_MILLISECONDS);
    inject(DestroyRef).onDestroy(() => clearInterval(clock));
    effect(() => {
      const dismissed = this.dismissed();
      const isNew = this.stale().some((task) => !dismissed.has(task.id));
      if (isNew && this.unpromptedDialogs.allowed()) {
        untracked(() => this.open.set(true));
      }
    });
  }

  isStale(taskId: string): boolean {
    return this.staleIds().has(taskId);
  }

  show(): void {
    this.open.set(true);
  }

  /** Closes the dialog; the worktrees it offered are not offered again on their own. */
  close(): void {
    const dismissed = new Set(this.dismissed());
    for (const task of this.stale()) {
      dismissed.add(task.id);
    }
    // Deleted tasks are forgotten, so the list does not grow forever.
    const known = new Set(this.tasks.tasks().map((task) => task.id));
    const kept = new Set([...dismissed].filter((taskId) => known.has(taskId)));
    this.dismissed.set(kept);
    this.open.set(false);
    try {
      localStorage.setItem(DISMISSED_STORAGE_KEY, JSON.stringify([...kept]));
    } catch {
      // Without storage, the choice lasts until the window closes.
    }
  }
}

function readDismissed(): ReadonlySet<string> {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(DISMISSED_STORAGE_KEY) ?? '[]');
    return new Set(Array.isArray(stored) ? stored.filter((id) => typeof id === 'string') : []);
  } catch {
    return new Set();
  }
}
