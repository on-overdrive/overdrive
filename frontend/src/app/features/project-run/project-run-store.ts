import { Injectable, inject, signal } from '@angular/core';
import {
  TerminalRole,
  type ProjectRunAddressesEvent,
  type ProjectRunChangedEvent,
  type Task,
} from '@backend/domain';
import { Service as ProjectRunsService } from '@backend/features/projectruns';
import { ToastStore } from '@core/notifications/toast-store';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { paneNode } from '@features/layout/layout-operations';
import { LayoutsStore } from '@features/layout/layouts-store';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';

/** The title of the tab a project runs in. */
export const RUN_TAB_TITLE = 'Run';

/**
 * Runs the project of a workspace with its run command, in a Run tab of the
 * workspace; a new run replaces the previous one of the workspace. The agent
 * of the workspace can start and stop it too.
 */
@Injectable({ providedIn: 'root' })
export class ProjectRunStore {
  private readonly layouts = inject(LayoutsStore);
  private readonly terminalStates = inject(TerminalStatesStore);
  private readonly toasts = inject(ToastStore);
  /** The terminal of the last run of each workspace. */
  private readonly terminals = signal<Record<string, string>>({});
  /** Where each run answers, by terminal. */
  private readonly addresses = signal<Record<string, string[]>>({});
  /** The runs the user interrupted, which did not fail. */
  private readonly interrupted = signal<ReadonlySet<string>>(new Set());
  /** The workspace whose run command the user is setting. */
  readonly configuring = signal<Task | undefined>(undefined);
  /** Whether the user came for the checks rather than for the run command. */
  readonly checksWanted = signal(false);
  /** The terminal of the failed run the agent is asked to fix, empty for none. */
  readonly repairing = signal('');

  constructor() {
    if (!inDesktopHost()) {
      return;
    }
    onRuntimeEvent<ProjectRunChangedEvent>(
      'project-run:changed',
      (change) => void this.followAgent(change),
    );
    onRuntimeEvent<ProjectRunAddressesEvent>('project-run:addresses', (event) =>
      this.setAddresses(event.terminalId, event.addresses ?? []),
    );
    void this.loadRuns();
  }

  terminalOf(taskId: string): string | undefined {
    return this.terminals()[taskId];
  }

  running(taskId: string): boolean {
    const terminalId = this.terminalOf(taskId);
    return terminalId !== undefined && this.terminalStates.stateOf(terminalId).running;
  }

  /** Where the project running in the terminal answers, such as http://localhost:4200/. */
  addressesOf(taskId: string, terminalId: string): string[] {
    return this.terminalOf(taskId) === terminalId && this.running(taskId)
      ? (this.addresses()[terminalId] ?? [])
      : [];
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

  /**
   * Runs the project, or asks how it runs when the user has not said yet, or
   * has not read the command an agent in a sandbox wrote.
   */
  async run(task: Task): Promise<void> {
    try {
      const configuration = await ProjectRunsService.Configuration(
        task.projectId,
        task.worktreePath,
      );
      if (!configuration.command || configuration.unchecked) {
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

  /** Interrupts the run as Ctrl+C would, keeping its output on screen; it then did not fail. */
  async stop(taskId: string): Promise<void> {
    const terminalId = this.terminalOf(taskId);
    if (!terminalId) {
      return;
    }
    this.markInterrupted(terminalId, true);
    try {
      await ProjectRunsService.Stop(terminalId);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  configure(task: Task): void {
    this.repairing.set('');
    this.checksWanted.set(false);
    this.configuring.set(task);
  }

  /** Opens the same settings at the command that checks the work of the agents. */
  configureChecks(task: Task): void {
    this.configure(task);
    this.checksWanted.set(true);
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

  /** Finds the runs that kept going while the interface restarted. */
  private async loadRuns(): Promise<void> {
    for (const run of (await ProjectRunsService.Runs()) ?? []) {
      if (!this.terminalOf(run.taskId)) {
        this.remember(run);
        this.setAddresses(run.terminalId, run.addresses ?? []);
        await this.terminalStates.refresh(run.terminalId);
      }
    }
  }

  /**
   * Shows a run the agent started. Its tab opens behind the one on screen:
   * the user may be typing there.
   */
  private async followAgent(change: ProjectRunChangedEvent): Promise<void> {
    this.remember(change);
    if (change.stopped) {
      return;
    }
    try {
      await this.terminalStates.refresh(change.terminalId);
      await this.layouts.openTabBehind(
        change.taskId,
        RUN_TAB_TITLE,
        paneNode(change.terminalId, TerminalRole.TerminalRoleScript),
      );
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  private remember(run: ProjectRunChangedEvent): void {
    this.markInterrupted(run.terminalId, run.stopped);
    this.terminals.update((terminals) => ({ ...terminals, [run.taskId]: run.terminalId }));
  }

  private setAddresses(terminalId: string, addresses: string[]): void {
    this.addresses.update((known) => ({ ...known, [terminalId]: addresses }));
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
