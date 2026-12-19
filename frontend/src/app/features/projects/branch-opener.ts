import { inject, Injectable } from '@angular/core';
import { TerminalRole, type LayoutNode, type Task } from '@backend/domain';
import { ToastStore } from '@core/notifications/toast-store';
import { AgentsStore } from '@core/workspace/agents-store';
import { SelectionStore } from '@core/workspace/selection-store';
import { TasksStore } from '@core/workspace/tasks-store';
import { LayoutsStore } from '@features/layout/layouts-store';
import { allPanes } from '@features/layout/tab-operations';
import { TerminalStatesStore } from '@features/layout/terminal-states-store';

/** Opens the branch of a project, with an agent when the settings ask for one. */
@Injectable({ providedIn: 'root' })
export class BranchOpener {
  private readonly selection = inject(SelectionStore);
  private readonly agents = inject(AgentsStore);
  private readonly tasks = inject(TasksStore);
  private readonly layouts = inject(LayoutsStore);
  private readonly terminalStates = inject(TerminalStatesStore);
  private readonly toasts = inject(ToastStore);
  /** The workspaces getting their agent, so a double click starts only one. */
  private readonly opening = new Set<string>();

  async open(main: Task): Promise<void> {
    this.selection.select(main.id);
    if (!this.agents.startsOnBranch() || !main.worktreePath || this.opening.has(main.id)) {
      return;
    }
    this.opening.add(main.id);
    try {
      await this.ensureAgent(main);
    } catch (error) {
      this.toasts.showFailure(error);
    } finally {
      this.opening.delete(main.id);
    }
  }

  /** Leaves a workspace whose agent runs as it is, else brings one up. */
  private async ensureAgent(main: Task): Promise<void> {
    await this.layouts.load(main.id);
    const layout = this.layouts.layouts()[main.id];
    const panes = layout ? allPanes(layout) : [];
    const states = await Promise.all(
      panes.map((pane) => this.terminalStates.refresh(pane.paneId ?? '')),
    );
    const agentRuns = panes.some(
      (pane, index) =>
        (isAgent(pane) && states[index].running) || states[index].detectedProvider !== '',
    );
    if (agentRuns) {
      return;
    }
    const agentIndex = panes.findIndex(isAgent);
    if (agentIndex < 0) {
      await this.startNewAgent(main);
      return;
    }
    const pane = panes[agentIndex];
    this.layouts.reveal(main.id, pane.paneId ?? '');
    // An agent that stopped keeps its output on screen, with the buttons to
    // start it again; one not started since the launch picks up its session.
    if (!states[agentIndex].exists) {
      const provider = pane.providerIdentifier || this.providerFor(main);
      await this.start(main, pane.paneId ?? '', provider, true);
    }
  }

  private async startNewAgent(main: Task): Promise<void> {
    const provider = this.providerFor(main);
    // Without any agent installed, the workspace opens as it is.
    if (!provider) {
      return;
    }
    const terminalId = await this.layouts.openAgentTab(
      main.id,
      this.agents.displayName(provider),
      provider,
    );
    await this.start(main, terminalId, provider, false);
  }

  private async start(
    main: Task,
    terminalId: string,
    provider: string,
    resume: boolean,
  ): Promise<void> {
    await this.terminalStates.whileStarting(terminalId, () =>
      this.tasks.startAgent(main.id, terminalId, provider, resume),
    );
  }

  /** The agent the workspace used already, else the default one, if installed. */
  private providerFor(main: Task): string {
    const installed = this.agents.installed().map((agent) => agent.identifier);
    return (
      [main.providerIdentifier, this.agents.defaultProvider()].find((identifier) =>
        installed.includes(identifier),
      ) ?? ''
    );
  }
}

function isAgent(pane: LayoutNode): boolean {
  return pane.role === TerminalRole.TerminalRoleAgent;
}
