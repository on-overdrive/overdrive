import { computed, effect, inject, Injectable, signal, untracked } from '@angular/core';
import { TaskStatus } from '@backend/domain';
import { Service as WorktreesService } from '@backend/features/worktrees';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { TasksStore } from '@core/workspace/tasks-store';
import { TaskCardItemsStore } from './task-card-items-store';

/** Pause between two measures: reading every file of every worktree takes a while. */
const MEASURE_INTERVAL_MILLISECONDS = 10 * 60_000;

/** What each workspace weighs on disk, measured only while the cards show it. */
@Injectable({ providedIn: 'root' })
export class WorktreeSizesStore {
  private readonly tasks = inject(TasksStore);
  private readonly items = inject(TaskCardItemsStore);
  private readonly sizes = signal<ReadonlyMap<string, number>>(new Map());
  /** The folders to measure; one being created is measured once it is complete. */
  private readonly paths = computed(
    () => {
      const ready = this.tasks
        .tasks()
        .filter((task) => task.worktreePath && task.status !== TaskStatus.TaskStatusCreating);
      return [...new Set(ready.map((task) => task.worktreePath))].sort();
    },
    { equal: (first, second) => first.join('\n') === second.join('\n') },
  );
  private readonly pending = new Set<string>();
  private measuring = false;

  constructor() {
    if (!inDesktopHost()) {
      return;
    }
    effect(() => {
      const paths = this.paths();
      if (this.items.isShown('size')) {
        untracked(() => this.measure(paths.filter((path) => !this.sizes().has(path))));
      }
    });
    setInterval(() => this.measure(this.paths()), MEASURE_INTERVAL_MILLISECONDS);
  }

  /** The bytes of a workspace, or undefined until they are measured. */
  ofPath(path: string): number | undefined {
    return this.sizes().get(path);
  }

  private measure(paths: string[]): void {
    paths.forEach((path) => this.pending.add(path));
    void this.measurePending();
  }

  /** One folder at a time, so the disk stays free for the agents. */
  private async measurePending(): Promise<void> {
    if (this.measuring) {
      return;
    }
    this.measuring = true;
    // A set also goes through what is added to it meanwhile.
    for (const path of this.pending) {
      this.pending.delete(path);
      if (this.items.isShown('size') && this.paths().includes(path)) {
        await this.measureOne(path);
      }
    }
    this.measuring = false;
  }

  private async measureOne(path: string): Promise<void> {
    let size: number | undefined;
    try {
      size = await WorktreesService.Size(path);
    } catch {
      // A folder that cannot be read shows no size, until the next measure.
    }
    this.sizes.update((sizes) => {
      const updated = new Map(sizes);
      if (size === undefined) {
        updated.delete(path);
      } else {
        updated.set(path, size);
      }
      return updated;
    });
  }
}
