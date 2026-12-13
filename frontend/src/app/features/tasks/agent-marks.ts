import { TaskStatus } from '@backend/domain';

/** The agents of a task that share a status. */
export interface AgentMark {
  status: TaskStatus;
  count: number;
}

/** The order of the marks: what calls for the user comes first. */
const STATUS_ORDER: TaskStatus[] = [
  TaskStatus.TaskStatusWaitingForInput,
  TaskStatus.TaskStatusFailed,
  TaskStatus.TaskStatusCompleted,
  TaskStatus.TaskStatusRunning,
  TaskStatus.TaskStatusIdle,
];

/**
 * Counts the agents of a task by status: those with a tab, and those at work
 * or with news without one. The status of the task stands in when its agents
 * tell nothing, such as while its worktree is created or after a restart.
 */
export function agentMarks(
  taskStatus: TaskStatus,
  openAgents: string[],
  statuses: Record<string, TaskStatus>,
): AgentMark[] {
  if (taskStatus === TaskStatus.TaskStatusCreating) {
    return [{ status: taskStatus, count: 1 }];
  }
  const active = Object.keys(statuses).filter(
    (terminalId) => statuses[terminalId] !== TaskStatus.TaskStatusIdle,
  );
  const found = [...new Set([...openAgents, ...active])].map(
    (terminalId) => statuses[terminalId] ?? TaskStatus.TaskStatusIdle,
  );
  if (active.length === 0) {
    found.splice(0, 1, taskStatus || TaskStatus.TaskStatusIdle);
  }
  return STATUS_ORDER.map((status) => ({
    status,
    count: found.filter((candidate) => candidate === status).length,
  })).filter((mark) => mark.count > 0);
}
