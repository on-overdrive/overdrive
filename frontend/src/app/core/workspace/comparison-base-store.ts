import { inject, Injectable, signal } from '@angular/core';
import { Service as TasksService } from '@backend/features/tasks';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';

const STORAGE_KEY = 'overdrive.comparison-bases';

/**
 * The branch each task compares its changes with, when it is not the default.
 * The backend has it too: the factory merges it before the checks.
 */
@Injectable({ providedIn: 'root' })
export class ComparisonBaseStore {
  private readonly chosen = signal<Record<string, string>>(readChosen());

  private readonly toasts = inject(ToastStore);

  constructor() {
    void this.shareChosen();
  }

  /** The branch chosen for a task; empty for the default. */
  chosenFor(taskId: string): string {
    return this.chosen()[taskId] ?? '';
  }

  /** Keeps the branch chosen for a task on this computer; empty goes back to the default. */
  choose(taskId: string, branch: string): void {
    const { [taskId]: _, ...others } = this.chosen();
    this.chosen.set(branch ? { ...others, [taskId]: branch } : others);
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(this.chosen()));
    } catch {
      // The choice lasts until the window closes.
    }
    void this.share(taskId, branch);
  }

  /** Gives the backend the choices made before it kept them. */
  private async shareChosen(): Promise<void> {
    const chosen = Object.entries(this.chosen());
    if (!inDesktopHost() || chosen.length === 0) {
      return;
    }
    try {
      const known = (await TasksService.ComparisonBases()) ?? {};
      for (const [taskId, branch] of chosen.filter(([id, name]) => known[id] !== name)) {
        // The user may have changed it meanwhile.
        if (this.chosenFor(taskId) === branch) {
          await TasksService.SetComparisonBase(taskId, branch);
        }
      }
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  private async share(taskId: string, branch: string): Promise<void> {
    if (!inDesktopHost()) {
      return;
    }
    try {
      await TasksService.SetComparisonBase(taskId, branch);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}

function readChosen(): Record<string, string> {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(STORAGE_KEY) ?? '{}');
    return stored && typeof stored === 'object' ? (stored as Record<string, string>) : {};
  } catch {
    return {};
  }
}
