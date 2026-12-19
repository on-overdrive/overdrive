import { inject, Injectable } from '@angular/core';
import type { Task } from '@backend/domain';
import { AgentsStore } from '@core/workspace/agents-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';

/** Starts a new agent in a new tab of a workspace. */
@Injectable({ providedIn: 'root' })
export class AgentStarter {
  private readonly selection = inject(SelectionStore);
  private readonly tasks = inject(TasksStore);
  private readonly layouts = inject(LayoutsStore);
  private readonly terminalStates = inject(TerminalStatesStore);
  private readonly agents = inject(AgentsStore);

  /**
   * Starts the agent given; account is the Claude account it runs with, null
   * for that of the project.
   */
  async start(task: Task, provider: string, account: string | null = null): Promise<void> {
    this.selection.select(task.id);
    const terminalId = await this.layouts.openAgentTab(
      task.id,
      this.agents.displayName(provider),
      provider,
    );
    await this.terminalStates.whileStarting(terminalId, () =>
      this.tasks.startAgent(task.id, terminalId, provider, false, '', account),
    );
    this.agents.rememberDefault(provider);
  }
}
