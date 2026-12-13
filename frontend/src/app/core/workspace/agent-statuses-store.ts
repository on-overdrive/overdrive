import { Injectable, computed, signal } from '@angular/core';
import { TaskStatus, type AgentStatusChangedEvent } from '@backend/domain';
import { Service as TasksService } from '@backend/features/tasks';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

/** The status of each agent, by terminal, for the tabs and cards that show them. */
@Injectable({ providedIn: 'root' })
export class AgentStatusesStore {
  private readonly byTask = signal<Record<string, Record<string, TaskStatus>>>({});
  private readonly statuses = computed<Record<string, TaskStatus>>(() =>
    Object.assign({}, ...Object.values(this.byTask())),
  );
  private readonly loadedTasks = new Set<string>();

  constructor() {
    onRuntimeEvent<AgentStatusChangedEvent>('agent:status-changed', (event) =>
      this.merge(event.taskId, { [event.terminalId]: event.status }),
    );
  }

  statusOf(terminalId: string): TaskStatus {
    return this.statuses()[terminalId] ?? TaskStatus.TaskStatusIdle;
  }

  /** The statuses of the agents of a task, by terminal. */
  ofTask(taskId: string): Record<string, TaskStatus> {
    return this.byTask()[taskId] ?? {};
  }

  /** Reads the statuses of the agents of a task once. */
  async load(taskId: string): Promise<void> {
    if (!inDesktopHost() || this.loadedTasks.has(taskId)) {
      return;
    }
    this.loadedTasks.add(taskId);
    const statuses = (await TasksService.AgentStatuses(taskId)) ?? {};
    this.merge(taskId, statuses as Record<string, TaskStatus>);
  }

  private merge(taskId: string, statuses: Record<string, TaskStatus>): void {
    this.byTask.update((byTask) => ({
      ...byTask,
      [taskId]: { ...byTask[taskId], ...statuses },
    }));
  }
}
