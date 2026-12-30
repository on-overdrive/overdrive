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
  /** Settles once the choices are read, or could not be. */
  readonly loaded = this.load();

  /** The branch chosen for a task; empty for the default. */
  chosenFor(taskId: string): string {
    return this.chosen()[taskId] ?? '';
  }

  /** Keeps the branch chosen for a task; empty goes back to the default. */
  async choose(taskId: string, branch: string): Promise<void> {
    const former = this.chosenFor(taskId);
    this.set(taskId, branch);
    if (!inDesktopHost()) {
      return;
    }
    try {
      await TasksService.SetComparisonBase(taskId, branch);
    } catch (error) {
      // What shows is what the factory would merge.
      if (this.chosenFor(taskId) === branch) {
        this.set(taskId, former);
      }
      this.toasts.showFailure(error);
    }
  }

  private set(taskId: string, branch: string): void {
    const { [taskId]: _, ...others } = this.chosen();
    this.chosen.set(branch ? { ...others, [taskId]: branch } : others);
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
      const known = (await TasksService.ComparisonBases()) ?? {};
      this.chosen.update((chosen) => ({ ...(known as Record<string, string>), ...chosen }));
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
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
