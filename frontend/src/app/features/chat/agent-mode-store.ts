import { Injectable, inject, signal } from '@angular/core';
import { SandboxChoice, type AgentSessionChangedEvent } from '@backend/domain';
import { Service as AgentsService, type Mode } from '@backend/features/agents';
import { Service as SessionsService } from '@backend/features/sessions';
import { Service as TasksService } from '@backend/features/tasks';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { UsageStore } from '@core/workspace/usage-store';

/** The permission mode of each running agent, and the switch that restarts it in another. */
@Injectable({ providedIn: 'root' })
export class AgentModeStore {
  private readonly usage = inject(UsageStore);
  /** The modes to choose from, by agent. */
  private readonly catalogs = signal<Record<string, Mode[]>>({});
  /** The mode of the running session of each agent terminal. */
  private readonly modes = signal<Record<string, string>>({});
  /** The terminals whose agent is restarting. */
  private readonly restarting = signal<ReadonlySet<string>>(new Set());
  private readonly watchedTasks = new Set<string>();

  constructor() {
    if (!inDesktopHost()) {
      return;
    }
    void AgentsService.Catalogs().then((catalogs) =>
      this.catalogs.set(
        Object.fromEntries(
          Object.entries(catalogs ?? {}).map(([provider, catalog]) => [
            provider,
            catalog?.modes ?? [],
          ]),
        ),
      ),
    );
    onRuntimeEvent<AgentSessionChangedEvent>('session:changed', (event) => {
      if (this.watchedTasks.has(event.taskId)) {
        void this.load(event.taskId);
      }
    });
  }

  modesOf(provider: string): Mode[] {
    return this.catalogs()[provider] ?? [];
  }

  /** The mode the agent of a terminal runs in; empty while unknown. */
  modeOf(terminalId: string): string {
    return this.modes()[terminalId] ?? '';
  }

  isRestarting(terminalId: string): boolean {
    return this.restarting().has(terminalId);
  }

  /** Follows the sessions of a task, to know the modes of its agents. */
  watch(taskId: string): void {
    if (!inDesktopHost() || this.watchedTasks.has(taskId)) {
      return;
    }
    this.watchedTasks.add(taskId);
    void this.load(taskId);
  }

  /** Restarts the agent of a terminal in another mode, resuming its conversation. */
  async switchTo(
    taskId: string,
    terminalId: string,
    providerIdentifier: string,
    mode: string,
  ): Promise<void> {
    this.restarting.update((terminals) => new Set(terminals).add(terminalId));
    try {
      await TasksService.RestartAgent({
        ...this.usage.runningChoice(terminalId),
        taskId,
        terminalId,
        providerIdentifier,
        resume: true,
        sessionId: '',
        startFresh: false,
        sandbox: SandboxChoice.SandboxChoiceDefault,
        mode,
      });
    } finally {
      this.restarting.update((terminals) => {
        const next = new Set(terminals);
        next.delete(terminalId);
        return next;
      });
    }
  }

  private async load(taskId: string): Promise<void> {
    const sessions = (await SessionsService.List(taskId)) ?? [];
    const running: Record<string, string> = {};
    for (const session of sessions) {
      if (!session.endedAt && !(session.terminalId in running)) {
        running[session.terminalId] = session.mode;
      }
    }
    const prefix = `${taskId}:`;
    this.modes.update((modes) => ({
      ...Object.fromEntries(
        Object.entries(modes).filter(([terminalId]) => !terminalId.startsWith(prefix)),
      ),
      ...running,
    }));
  }
}
