import { Injectable, inject } from '@angular/core';
import { TerminalRole, type AgentSession } from '@backend/domain';
import { ToastStore } from '@core/notifications/toast-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { paneNode } from '@features/layout/layout-operations';
import { LayoutsStore } from '@features/layout/layouts-store';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';

/** What the user can do with a session of the history: see it, stop it, resume it. */
@Injectable({ providedIn: 'root' })
export class SessionActions {
  private readonly layouts = inject(LayoutsStore);
  private readonly terminalStates = inject(TerminalStatesStore);
  private readonly tasks = inject(TasksStore);
  private readonly selection = inject(SelectionStore);
  private readonly toasts = inject(ToastStore);

  /** Whether the terminal of the session still has a pane to show. */
  canShow(session: AgentSession): boolean {
    return this.layouts.tabOf(session.taskId, session.terminalId) !== undefined;
  }

  /** Shows the tab and the pane of the session's terminal. */
  show(session: AgentSession): void {
    this.selection.select(session.taskId);
    this.layouts.reveal(session.taskId, session.terminalId);
  }

  async stop(session: AgentSession): Promise<void> {
    try {
      await this.terminalStates.close(session.terminalId);
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }

  /**
   * Continues the session in its own terminal, or in a new tab when another
   * agent runs there now, then shows it.
   */
  async resume(session: AgentSession): Promise<void> {
    const task = this.tasks.tasks().find((candidate) => candidate.id === session.taskId);
    if (!task) {
      return;
    }
    try {
      await this.layouts.load(task.id);
      const state = await this.terminalStates.refresh(session.terminalId);
      let terminalId = session.terminalId;
      if (state.running) {
        terminalId = await this.layouts.openAgentTab(
          task.id,
          task.title,
          session.providerIdentifier,
        );
      } else if (!this.layouts.tabOf(task.id, terminalId)) {
        await this.layouts.openTab(task.id, task.title, {
          ...paneNode(terminalId, TerminalRole.TerminalRoleAgent),
          providerIdentifier: session.providerIdentifier,
        });
      }
      await this.tasks.startAgent(
        task.id,
        terminalId,
        session.providerIdentifier,
        true,
        session.id,
      );
      await this.terminalStates.refresh(terminalId);
      this.show({ ...session, terminalId });
    } catch (error) {
      this.toasts.showFailure(error);
    }
  }
}
