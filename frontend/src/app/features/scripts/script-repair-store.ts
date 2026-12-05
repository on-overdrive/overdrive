import { Injectable, inject, signal } from '@angular/core';
import { type ScriptFailedEvent, type Task } from '@backend/domain';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { PanelsStore } from '@core/workspace/panels-store';

/** The settings section of the scripts, and of the worktree hooks. */
const SCRIPTS_SECTION = 'scripts';
const WORKTREE_HOOKS_SECTION = 'worktreeHooks';

/** A failed script the user asked the default agent to fix, from the terminal it ran in. */
export type ScriptRepair =
  | { kind: 'script'; scriptId: string; terminalId: string }
  | { kind: 'worktreeHook'; projectId: string; terminalId: string };

/**
 * Opens the settings of a script or a worktree hook that failed, where the
 * default agent fixes it from what it printed. The settings take the request
 * once they show it.
 */
@Injectable({ providedIn: 'root' })
export class ScriptRepairStore {
  private readonly panels = inject(PanelsStore);
  /** The saved script each failed run ran, by terminal. */
  private readonly failedScripts = signal<Record<string, string>>({});
  readonly pending = signal<ScriptRepair | undefined>(undefined);

  constructor() {
    onRuntimeEvent<ScriptFailedEvent>('script:failed', (failure) => {
      if (failure.scriptId) {
        this.failedScripts.update((scripts) => ({
          ...scripts,
          [failure.terminalId]: failure.scriptId,
        }));
      }
    });
  }

  /** Whether the terminal holds a saved script that failed. */
  scriptFailed(terminalId: string): boolean {
    return terminalId in this.failedScripts();
  }

  repairScript(terminalId: string): void {
    const scriptId = this.failedScripts()[terminalId];
    if (scriptId) {
      this.pending.set({ kind: 'script', scriptId, terminalId });
      this.panels.openSettings(SCRIPTS_SECTION);
    }
  }

  /** Fixes the worktree hooks of the project of the task, from its Setup terminal. */
  repairWorktreeHook(task: Task, terminalId: string): void {
    this.pending.set({ kind: 'worktreeHook', projectId: task.projectId, terminalId });
    this.panels.openSettings(WORKTREE_HOOKS_SECTION);
  }

  /** Takes the request of a kind, once its settings show it. */
  take<Kind extends ScriptRepair['kind']>(
    kind: Kind,
  ): Extract<ScriptRepair, { kind: Kind }> | undefined {
    const pending = this.pending();
    if (pending?.kind !== kind) {
      return undefined;
    }
    this.pending.set(undefined);
    return pending as Extract<ScriptRepair, { kind: Kind }>;
  }
}
