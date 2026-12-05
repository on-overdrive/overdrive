import { Injectable, inject, signal } from '@angular/core';
import { TerminalRole, type Task } from '@backend/domain';
import { Service as ProjectRunsService } from '@backend/features/projectruns';
import { Service as TerminalService } from '@backend/features/terminals';
import { ToastStore } from '@core/notifications/toast-store';
import { paneNode } from '@features/layout/layout-operations';
import { LayoutsStore } from '@features/layout/layouts-store';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';

/** The character Ctrl+C sends to a terminal. */
const INTERRUPT = '\x03';

/** The title of the tab a project runs in. */
const RUN_TAB_TITLE = 'Run';

/**
 * Runs the project of a workspace with its run command, in a Run tab of the
 * workspace; a new run replaces the previous one of the workspace.
 */
@Injectable({ providedIn: 'root' })
export class ProjectRunStore {
  private readonly layouts = inject(LayoutsStore);
  private readonly terminalStates = inject(TerminalStatesStore);
  private readonly toasts = inject(ToastStore);
  /** The terminal of the last run of each workspace. */
  private readonly terminals = signal<Record<string, string>>({});
  /** The runs the user interrupted, which did not fail. */
  private readonly interrupted = signal<ReadonlySet<string>>(new Set());
  /** The workspace whose run command the user is setting. */
  readonly configuring = signal<Task | undefined>(undefined);
  /** The terminal of the failed run the agent is asked to fix, empty for none. */
  readonly repairing = signal('');

  terminalOf(taskId: string): string | undefined {
    return this.terminals()[taskId];
  }

  running(taskId: string): boolean {
    const terminalId = this.terminalOf(taskId);
    return terminalId !== undefined && this.terminalStates.stateOf(terminalId).running;
  }

  /**
   * Whether the terminal is the last run of the workspace and ended by
   * itself: a run command should keep running until the user stops it.
   */
  failed(taskId: string, terminalId: string): boolean {
    const state = this.terminalStates.stateOf(terminalId);
    return (
      this.terminalOf(taskId) === terminalId &&
      state.exists &&
      !state.running &&
      !this.interrupted().has(terminalId)
    );
  }

  /** Runs the project, or asks how it runs when the user has not said yet. */
  async run(task: Task): Promise<void> {
    try {
      const configuration = await ProjectRunsService.Configuration(
        task.projectId,
        task.worktreePath,
      );
      if (!configuration.command) {
        this.configuring.set(task);
        return;
      }
    } catch (error) {
      this.toasts.showFailure(error);
      return;
    }
    await this.start(task);
  }

  /** Starts the saved command, in place of the previous run of the workspace. */
  async start(task: Task): Promise<void> {
    const previous = this.terminalOf(task.id);
    const terminalId = previous ?? crypto.randomUUID();
    if (previous) {
      await this.terminalStates.close(previous);
    }
    this.markInterrupted(terminalId, false);
    try {
      await ProjectRunsService.Run({
        projectId: task.projectId,
        taskId: task.id,
        terminalId,
        workspaceDirectory: task.worktreePath,
      });
    } catch (error) {
      this.toasts.showFailure(error);
      return;
    }
    this.terminals.update((terminals) => ({ ...terminals, [task.id]: terminalId }));
    await this.terminalStates.refresh(terminalId);
    await this.layouts.load(task.id);
    if (!this.layouts.reveal(task.id, terminalId)) {
      await this.layouts.openTab(
        task.id,
        RUN_TAB_TITLE,
        paneNode(terminalId, TerminalRole.TerminalRoleScript),
      );
    }
  }

  /** Interrupts the run as Ctrl+C would, keeping its output on screen. */
  async stop(taskId: string): Promise<void> {
    const terminalId = this.terminalOf(taskId);
    if (!terminalId) {
      return;
    }
    this.markInterrupted(terminalId, true);
    try {
      await TerminalService.Write(terminalId, INTERRUPT);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  configure(task: Task): void {
    this.repairing.set('');
    this.configuring.set(task);
  }

  /** Asks the default agent to fix the run command from the output of the failed run. */
  repair(task: Task): void {
    const terminalId = this.terminalOf(task.id);
    if (!terminalId) {
      return;
    }
    this.repairing.set(terminalId);
    this.configuring.set(task);
  }

  private markInterrupted(terminalId: string, interrupted: boolean): void {
    this.interrupted.update((terminals) => {
      const next = new Set(terminals);
      if (interrupted) {
        next.add(terminalId);
      } else {
        next.delete(terminalId);
      }
      return next;
    });
  }
}
