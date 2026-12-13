import { Injectable, inject, signal } from '@angular/core';
import { TerminalRole, type TerminalLayout } from '@backend/domain';
import { Service as LayoutsService } from '@backend/features/layouts';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { LayoutsStore } from './layouts-store';
import { allPanes } from './tab-operations';
import { TerminalStatesStore } from './terminal-states-store';

/** The agents open in the tabs of each task, also of those not opened yet. */
@Injectable({ providedIn: 'root' })
export class AgentTabsStore {
  private readonly layouts = inject(LayoutsStore);
  private readonly terminals = inject(TerminalStatesStore);
  /**
   * The saved layouts of the tasks the user did not open. They stay out of
   * the layouts store, which would no longer read them when the task opens.
   */
  private readonly saved = signal<Record<string, TerminalLayout>>({});
  private readonly requested = new Set<string>();

  /** Reads the saved tabs of a task once. */
  async load(taskId: string): Promise<void> {
    if (!inDesktopHost() || this.requested.has(taskId)) {
      return;
    }
    this.requested.add(taskId);
    try {
      const layout = await LayoutsService.Get(taskId);
      this.saved.update((saved) => ({ ...saved, [taskId]: layout }));
    } catch {
      // The card shows the status of the task alone; the next one asks again.
      this.requested.delete(taskId);
    }
  }

  /** The terminals of the agents, those started by hand in a shell included. */
  ofTask(taskId: string): string[] {
    const layout = this.layouts.layouts()[taskId] ?? this.saved()[taskId];
    if (!layout) {
      return [];
    }
    return allPanes(layout)
      .filter(
        (pane) =>
          pane.role === TerminalRole.TerminalRoleAgent ||
          !!this.terminals.stateOf(pane.paneId ?? '').detectedProvider,
      )
      .map((pane) => pane.paneId ?? '');
  }
}
