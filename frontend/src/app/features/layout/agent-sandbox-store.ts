import { Injectable, inject, signal } from '@angular/core';
import { SandboxChoice, type AgentSessionChangedEvent } from '@backend/domain';
import { Service as AgentsService } from '@backend/features/agents';
import { Service as SessionsService } from '@backend/features/sessions';
import { Service as TasksService } from '@backend/features/tasks';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { UsageStore } from '@core/workspace/usage-store';

/** Whether the agent of a terminal runs in a sandbox; empty while unknown. */
export type AgentSandbox = '' | 'on' | 'off';

/** Whether each running agent is sandboxed, and the switch that restarts it in or out. */
@Injectable({ providedIn: 'root' })
export class AgentSandboxStore {
  private readonly usage = inject(UsageStore);
  /** The agents that can run in a sandbox on this system. */
  private readonly sandboxable = signal<ReadonlySet<string>>(new Set());
  /** The sandbox of the running session of each agent terminal. */
  private readonly sandboxes = signal<Record<string, AgentSandbox>>({});
  /** The terminals whose agent is restarting. */
  private readonly restarting = signal<ReadonlySet<string>>(new Set());
  private readonly watchedTasks = new Set<string>();

  constructor() {
    if (!inDesktopHost()) {
      return;
    }
    void AgentsService.Catalogs().then((catalogs) =>
      this.sandboxable.set(
        new Set(
          Object.entries(catalogs ?? {})
            .filter(([, catalog]) => catalog?.sandboxable)
            .map(([identifier]) => identifier),
        ),
      ),
    );
    onRuntimeEvent<AgentSessionChangedEvent>('session:changed', (event) => {
      if (this.watchedTasks.has(event.taskId)) {
        void this.load(event.taskId);
      }
    });
  }

  canSandbox(provider: string): boolean {
    return this.sandboxable().has(provider);
  }

  sandboxOf(terminalId: string): AgentSandbox {
    return this.sandboxes()[terminalId] ?? '';
  }

  isRestarting(terminalId: string): boolean {
    return this.restarting().has(terminalId);
  }

  /** Follows the sessions of a task, to know how its agents run. */
  watch(taskId: string): void {
    if (!inDesktopHost() || this.watchedTasks.has(taskId)) {
      return;
    }
    this.watchedTasks.add(taskId);
    void this.load(taskId);
  }

  /** Restarts the agent of a terminal in the sandbox or out of it, resuming its conversation. */
  async toggle(taskId: string, terminalId: string): Promise<void> {
    const sandbox =
      this.sandboxOf(terminalId) === 'on'
        ? SandboxChoice.SandboxChoiceOff
        : SandboxChoice.SandboxChoiceOn;
    this.restarting.update((terminals) => new Set(terminals).add(terminalId));
    try {
      await TasksService.RestartAgent({
        ...this.usage.runningChoice(terminalId),
        taskId,
        terminalId,
        providerIdentifier: '',
        resume: true,
        sessionId: '',
        startFresh: false,
        sandbox,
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
    const running: Record<string, AgentSandbox> = {};
    for (const session of sessions) {
      if (!session.endedAt && !(session.terminalId in running)) {
        running[session.terminalId] =
          session.sandbox === SandboxChoice.SandboxChoiceOn ? 'on' : 'off';
      }
    }
    const prefix = `${taskId}:`;
    this.sandboxes.update((sandboxes) => ({
      ...Object.fromEntries(
        Object.entries(sandboxes).filter(([terminalId]) => !terminalId.startsWith(prefix)),
      ),
      ...running,
    }));
  }
}
