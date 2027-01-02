import { inject, Injectable, signal } from '@angular/core';
import type { Task } from '@backend/domain';
import { Service as DiffsService } from '@backend/features/diffs';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { ComparisonBaseStore } from '@core/workspace/comparison-base-store';
import { ProjectsStore } from '@core/workspace/projects-store';

/** Whether the branches of the tasks have something to review, compared as their review does. */
@Injectable({ providedIn: 'root' })
export class TaskChanges {
  private readonly bases = inject(ComparisonBaseStore);
  private readonly projects = inject(ProjectsStore);

  private readonly changed = signal<ReadonlyMap<string, boolean>>(new Map());
  /** Counts the readings of each task, so a slow one never replaces a newer one. */
  private readonly readings = new Map<string, number>();

  /** Undefined until it was read. */
  of(taskId: string): boolean | undefined {
    return this.changed().get(taskId);
  }

  /** Reads whether there is something to review; what cannot be told is left to the review. */
  async read(task: Task): Promise<boolean> {
    const reading = (this.readings.get(task.id) ?? 0) + 1;
    this.readings.set(task.id, reading);
    const changed = await this.compare(task).catch(() => true);
    if (reading === this.readings.get(task.id)) {
      this.changed.update((known) => new Map(known).set(task.id, changed));
    }
    return changed;
  }

  private async compare({ id, projectId, worktreePath }: Task): Promise<boolean> {
    if (!inDesktopHost() || !worktreePath) {
      return true;
    }
    await this.bases.loaded;
    const base = this.bases.chosenFor(id) || this.projects.find(projectId)?.baseBranch;
    return !base || (await DiffsService.DiffersFromBase(worktreePath, base)) !== false;
  }
}
