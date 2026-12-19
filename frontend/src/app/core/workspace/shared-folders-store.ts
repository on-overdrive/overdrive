import { Injectable, inject, signal } from '@angular/core';
import { TaskStatus, type AgentsIntroducedEvent } from '@backend/domain';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { AgentStatusesStore } from './agent-statuses-store';

/** The agents at work at the same time in the folder of a task. */
@Injectable({ providedIn: 'root' })
export class SharedFoldersStore {
  private readonly statuses = inject(AgentStatusesStore);
  /** The agents Overdrive told about each agent, by terminal. */
  private readonly introduced = signal<Record<string, string[]>>({});

  constructor() {
    onRuntimeEvent<AgentsIntroducedEvent>('agents:introduced', (event) =>
      this.introduced.update((introduced) => ({
        ...introduced,
        [event.terminalId]: [
          ...new Set([
            ...(introduced[event.terminalId] ?? []),
            ...(event.neighbourTerminalIds ?? []),
          ]),
        ],
      })),
    );
  }

  /** The terminals of the other agents at work, while this one works too. */
  neighboursOf(taskId: string, terminalId: string): string[] {
    const statuses = this.statuses.ofTask(taskId);
    if (statuses[terminalId] !== TaskStatus.TaskStatusRunning) {
      return [];
    }
    return Object.keys(statuses).filter(
      (other) => other !== terminalId && statuses[other] === TaskStatus.TaskStatusRunning,
    );
  }

  /** Whether one of two agents was told about the other, and can write to it. */
  inSync(terminalId: string, other: string): boolean {
    const introduced = this.introduced();
    return !!introduced[terminalId]?.includes(other) || !!introduced[other]?.includes(terminalId);
  }
}
