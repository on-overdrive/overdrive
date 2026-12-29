import { Injectable, signal } from '@angular/core';

const STORAGE_KEY = 'overdrive.comparison-bases';

/** The branch each task compares its changes with, when it is not the default. */
@Injectable({ providedIn: 'root' })
export class ComparisonBaseStore {
  private readonly chosen = signal<Record<string, string>>(readChosen());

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
