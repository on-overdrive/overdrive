import { Injectable, computed, signal } from '@angular/core';
import {
  Service as ScriptsService,
  type Interpreter,
  type Script,
} from '@backend/features/scripts';
import { inDesktopHost } from '@core/runtime/desktop-host';

/** The global scripts and the environments they can run in. */
@Injectable({ providedIn: 'root' })
export class ScriptsStore {
  readonly scripts = signal<Script[]>([]);
  readonly interpreters = signal<Interpreter[]>([]);
  /** The interpreters installed on this computer, the only ones offered. */
  readonly availableInterpreters = computed(() =>
    this.interpreters().filter((interpreter) => interpreter.available),
  );

  /** The scripts run most recently first, then those never run, in their saved order. */
  readonly byRecentRun = computed(() =>
    [...this.scripts()].sort(
      (left, right) => runTimeOf(right.lastRunAt) - runTimeOf(left.lastRunAt),
    ),
  );

  constructor() {
    void this.refresh();
  }

  async refresh(): Promise<void> {
    if (!inDesktopHost()) {
      return;
    }
    const [scripts, interpreters] = await Promise.all([
      ScriptsService.List(),
      ScriptsService.Interpreters(),
    ]);
    this.scripts.set(scripts ?? []);
    this.interpreters.set(interpreters ?? []);
  }

  interpreter(identifier: string): Interpreter | undefined {
    return this.interpreters().find((interpreter) => interpreter.identifier === identifier);
  }

  /** Saves a script and returns it as stored, with its identifier. */
  async save(script: Script): Promise<Script> {
    const saved = await ScriptsService.Save(script);
    this.scripts.update((scripts) =>
      scripts.some((candidate) => candidate.id === saved.id)
        ? scripts.map((candidate) => (candidate.id === saved.id ? saved : candidate))
        : [...scripts, saved],
    );
    return saved;
  }

  /** Notes that a script just started, as the backend did. */
  noteRun(id: string): void {
    const lastRunAt = new Date().toISOString();
    this.scripts.update((scripts) =>
      scripts.map((script) => (script.id === id ? { ...script, lastRunAt } : script)),
    );
  }

  async remove(id: string): Promise<void> {
    await ScriptsService.Delete(id);
    this.scripts.update((scripts) => scripts.filter((script) => script.id !== id));
  }
}

/** When a script last ran, in milliseconds; never runs first in time. */
function runTimeOf(lastRunAt: string | null): number {
  return lastRunAt ? new Date(lastRunAt).getTime() : 0;
}
