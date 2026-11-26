import { Injectable, signal } from '@angular/core';
import { TaskStatus, type AgentStatusChangedEvent } from '@backend/domain';
import { Service as TasksService } from '@backend/features/tasks';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

/** The status of each agent, by terminal, for the tabs that show them. */
@Injectable({ providedIn: 'root' })
export class AgentStatusesStore {
  readonly statuses = signal<Record<string, TaskStatus>>({});
  private readonly loadedTasks = new Set<string>();

  constructor() {
    onRuntimeEvent<AgentStatusChangedEvent>('agent:status-changed', (event) =>
      this.statuses.update((statuses) => ({ ...statuses, [event.terminalId]: event.status })),
    );
  }

  statusOf(terminalId: string): TaskStatus {
    return this.statuses()[terminalId] ?? TaskStatus.TaskStatusIdle;
  }

  /** Reads the statuses of the agents of a task once. */
  async load(taskId: string): Promise<void> {
    if (!inDesktopHost() || this.loadedTasks.has(taskId)) {
      return;
    }
    this.loadedTasks.add(taskId);
    const statuses = (await TasksService.AgentStatuses(taskId)) ?? {};
    this.statuses.update((current) => ({
      ...current,
      ...(statuses as Record<string, TaskStatus>),
    }));
  }
}
