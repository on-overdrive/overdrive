import { Injectable, inject } from '@angular/core';
import { TerminalRole, type ScriptFailedEvent, type TerminalExitedEvent } from '@backend/domain';
import { Scope, Service as ScriptsService, type Script } from '@backend/features/scripts';
import { ScriptsStore } from '@core/scripts/scripts-store';
import { ToastStore } from '@core/notifications/toast-store';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { paneNode } from '@features/layout/layout-operations';
import { LayoutsStore } from '@features/layout/layouts-store';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';
import { GlobalRunsStore } from './global-runs-store';
import { I18nStore } from '@shared/i18n/i18n-store';

/** A run started without its terminal on screen. */
interface QuietRun {
  name: string;
  taskId: string;
}

/**
 * Runs a script: in a new tab of the workspace on screen, or in the scripts
 * panel shared by every workspace for a global script or when no workspace is
 * open. A script can also run out of sight: a notice tells when it ends.
 */
@Injectable({ providedIn: 'root' })
export class ScriptRunner {
  private readonly tasks = inject(TasksStore);
  private readonly layouts = inject(LayoutsStore);
  private readonly terminalStates = inject(TerminalStatesStore);
  private readonly toasts = inject(ToastStore);
  private readonly i18n = inject(I18nStore);
  private readonly globalRuns = inject(GlobalRunsStore);
  private readonly selection = inject(SelectionStore);
  private readonly scripts = inject(ScriptsStore);
  /** Runs whose terminal is not on screen, by terminal. */
  private readonly quietRuns = new Map<string, QuietRun>();

  constructor() {
    onRuntimeEvent<ScriptFailedEvent>('script:failed', (failure) =>
      this.toasts.show(
        this.i18n.t('{name} failed with exit code {code}', {
          name: failure.name,
          code: failure.exitCode,
        }),
        'error',
        {
          label: 'Show',
          run: () => this.showRun(failure.taskId, failure.terminalId, failure.name),
        },
      ),
    );
    // A run out of sight tells when it ends well; a failure tells on its own.
    onRuntimeEvent<TerminalExitedEvent>('terminal:exited', (event) => {
      const run = this.quietRuns.get(event.terminalId);
      this.quietRuns.delete(event.terminalId);
      if (run && event.exitCode === 0) {
        this.toasts.show(this.i18n.t('{name} finished', { name: run.name }), 'success', {
          label: 'Show',
          run: () => this.showRun(run.taskId, event.terminalId, run.name),
        });
      }
    });
  }

  async run(script: Script): Promise<void> {
    const task = this.tasks.selectedTask();
    if (script.scope === Scope.ScopeGlobal || !task) {
      const reveal = !script.hideTerminal && this.globalRuns.openOnStart();
      const terminalId = await this.globalRuns.run(script, reveal, script.hideTerminal);
      if (terminalId) {
        this.scripts.noteRun(script.id);
      }
      if (terminalId && !reveal) {
        this.announceQuietRun(script, '', terminalId);
      }
      return;
    }
    const terminalId = crypto.randomUUID();
    try {
      await ScriptsService.Run({
        scriptId: script.id,
        terminalId,
        taskId: task.id,
        workspaceDirectory: task.worktreePath,
      });
      this.scripts.noteRun(script.id);
      await this.terminalStates.refresh(terminalId);
      if (script.hideTerminal) {
        this.announceQuietRun(script, task.id, terminalId);
      } else {
        await this.openTab(task.id, terminalId, script.name);
      }
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /**
   * Shows the terminal of a run: in the scripts panel, or in a tab of its
   * workspace, opened for a run that had none.
   */
  showRun(taskId: string, terminalId: string, name: string): void {
    if (!taskId) {
      if (this.globalRuns.has(terminalId)) {
        this.globalRuns.show(terminalId);
      }
      return;
    }
    this.selection.select(taskId);
    void this.layouts.load(taskId).then(async () => {
      if (!this.layouts.reveal(taskId, terminalId)) {
        await this.openTab(taskId, terminalId, name);
        this.layouts.reveal(taskId, terminalId);
      }
    });
  }

  private announceQuietRun(script: Script, taskId: string, terminalId: string): void {
    this.quietRuns.set(terminalId, { name: script.name, taskId });
    this.toasts.show(this.i18n.t('{name} is running', { name: script.name }), 'information', {
      label: 'Show',
      run: () => this.showRun(taskId, terminalId, script.name),
    });
  }

  private openTab(taskId: string, terminalId: string, name: string): Promise<void> {
    return this.layouts.openTab(
      taskId,
      name,
      paneNode(terminalId, TerminalRole.TerminalRoleScript),
    );
  }
}
