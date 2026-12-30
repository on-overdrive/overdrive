import { inject, Injectable, signal } from '@angular/core';
import { Service as TasksService } from '@backend/features/tasks';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';

/** Where the choices were kept before the backend had them. */
const FORMER_STORAGE_KEY = 'overdrive.comparison-bases';

/**
 * The branch each task compares its changes with, when it is not the default.
 * The backend keeps it: the factory merges that branch before the checks.
 */
@Injectable({ providedIn: 'root' })
export class ComparisonBaseStore {
  private readonly toasts = inject(ToastStore);
  private readonly chosen = signal<Record<string, string>>({});
  /** What the backend has, to come back to when it refuses a change. */
  private kept: Record<string, string> = {};
  /** The tasks whose branch the user chose before the choices were read. */
  private readonly chosenEarly = new Set<string>();
  /** Settles once the choices are read, or could not be. */
  readonly loaded = this.load();
  /** The last save, for the next one to wait: they reach the backend in order. */
  private saving = this.loaded;

  /** The branch chosen for a task; empty for the default. */
  chosenFor(taskId: string): string {
    return this.chosen()[taskId] ?? '';
  }

  /** Keeps the branch chosen for a task; empty goes back to the default. */
  choose(taskId: string, branch: string): Promise<void> {
    this.chosenEarly.add(taskId);
    this.chosen.update((chosen) => withChoice(chosen, taskId, branch));
    if (!inDesktopHost()) {
      return Promise.resolve();
    }
    // After the former choices too, which would replace this one.
    this.saving = this.saving.then(() => this.save(taskId, branch));
    return this.saving;
  }

  private async save(taskId: string, branch: string): Promise<void> {
    try {
      await TasksService.SetComparisonBase(taskId, branch);
      this.kept = withChoice(this.kept, taskId, branch);
    } catch (error) {
      // What shows is what the factory would merge.
      if (this.chosenFor(taskId) === branch) {
        const kept = this.kept[taskId] ?? '';
        this.chosen.update((chosen) => withChoice(chosen, taskId, kept));
      }
      this.toasts.showFailure(error);
    }
  }

  private async load(): Promise<void> {
    if (!inDesktopHost()) {
      return;
    }
    try {
      const former = readFormer();
      for (const [taskId, branch] of Object.entries(former)) {
        await TasksService.SetComparisonBase(taskId, branch);
      }
      forgetFormer();
      this.kept = ((await TasksService.ComparisonBases()) ?? {}) as Record<string, string>;
      const others = Object.entries(this.kept).filter(([taskId]) => !this.chosenEarly.has(taskId));
      this.chosen.update((chosen) => ({ ...Object.fromEntries(others), ...chosen }));
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

/** The choices with that of a task changed; none for an empty branch. */
function withChoice(
  choices: Record<string, string>,
  taskId: string,
  branch: string,
): Record<string, string> {
  const { [taskId]: _, ...others } = choices;
  return branch ? { ...others, [taskId]: branch } : others;
}

function readFormer(): Record<string, string> {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(FORMER_STORAGE_KEY) ?? '{}');
    return stored && typeof stored === 'object' ? (stored as Record<string, string>) : {};
  } catch {
    return {};
  }
}

function forgetFormer(): void {
  try {
    localStorage.removeItem(FORMER_STORAGE_KEY);
  } catch {
    // They are given again at the next start.
  }
}
