import { computed, inject } from '@angular/core';
import { TerminalRole, type Task } from '@backend/domain';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { ProjectRunStore } from '@features/project-run/project-run-store';
import { ScriptRepairStore } from '@features/scripts/script-repair-store';
import type { TerminalState } from './terminal-states-store';

/** The pane whose run of the project, setup or script this follows. */
export interface PaneRunHost {
  task: () => Task;
  paneId: () => string;
  role: () => TerminalRole;
  state: () => TerminalState;
}

/**
 * The run of the project a pane may hold, and the repair of what failed in
 * it, a run, a setup or a saved script. Built in the injection context of the pane.
 */
export class PaneRun {
  readonly projectRuns = inject(ProjectRunStore);
  private readonly contextMenu = inject(ContextMenuStore);
  private readonly scriptRepairs = inject(ScriptRepairStore);
  private readonly agents = inject(AgentsStore);
  /** Where the project running in this pane answers. */
  readonly addresses = computed(() =>
    this.projectRuns.addressesOf(this.host.task().id, this.host.paneId()),
  );
  /** Whether the pane holds a run of the project, a setup or a saved script that failed. */
  private readonly repairable = computed(() => {
    const paneId = this.host.paneId();
    const state = this.host.state();
    const failed = !state.running && state.exitCode !== 0;
    return (
      this.projectRuns.failed(this.host.task().id, paneId) ||
      (failed && this.host.role() === TerminalRole.TerminalRoleSetup) ||
      (failed && this.scriptRepairs.scriptFailed(paneId))
    );
  });
  /** The agent asked to fix what failed; empty when nothing can be fixed. */
  readonly repairAgent = computed(() =>
    this.repairable() ? this.agents.displayName(this.agents.defaultProvider()) : '',
  );

  constructor(private readonly host: PaneRunHost) {}

  openMenu(event: MouseEvent): void {
    event.preventDefault();
    const task = this.host.task();
    const running = this.projectRuns.running(task.id);
    this.contextMenu.openAt(event, [
      running
        ? {
            label: 'Stop the project',
            icon: 'stop',
            run: () => void this.projectRuns.stop(task.id),
          }
        : { label: 'Run the project', icon: 'play', run: () => void this.projectRuns.run(task) },
      ...(running
        ? [
            {
              label: 'Run again',
              icon: 'refresh' as const,
              run: () => void this.projectRuns.start(task),
            },
          ]
        : []),
      {
        label: 'Configure the run command…',
        icon: 'settings',
        run: () => this.projectRuns.configure(task),
      },
    ]);
  }

  /** Asks the default agent to fix what failed in this pane, from what it printed. */
  repair(): void {
    const task = this.host.task();
    const paneId = this.host.paneId();
    if (this.projectRuns.failed(task.id, paneId)) {
      this.projectRuns.repair(task);
    } else if (this.host.role() === TerminalRole.TerminalRoleSetup) {
      this.scriptRepairs.repairWorktreeHook(task, paneId);
    } else {
      this.scriptRepairs.repairScript(paneId);
    }
  }
}
