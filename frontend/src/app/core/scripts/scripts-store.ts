import { Injectable, signal } from '@angular/core';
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

  async remove(id: string): Promise<void> {
    await ScriptsService.Delete(id);
    this.scripts.update((scripts) => scripts.filter((script) => script.id !== id));
  }
}
