import { TaskStatus } from '@backend/domain';

/** Statuses of an agent in the middle of its work, which a restart would cut. */
const WORKING_STATUSES: ReadonlySet<TaskStatus> = new Set([
  TaskStatus.TaskStatusCreating,
  TaskStatus.TaskStatusRunning,
  TaskStatus.TaskStatusWaitingForInput,
]);

/** What a restart would cut, so it waits for it to end. */
export interface RestartBlockers {
  /** Tasks being created, whose agent would never start. */
  creating: number;
  /** Agents and scripts that would stop. */
  sessions: number;
}

/**
 * Sessions that survive the restart block nothing; the creation of a task is
 * driven by the application, so it always does.
 */
export function restartBlockers(
  statuses: readonly TaskStatus[],
  runningScripts: number,
  sessionsSurvive: boolean,
): RestartBlockers {
  if (sessionsSurvive) {
    const creating = statuses.filter((status) => status === TaskStatus.TaskStatusCreating).length;
    return { creating, sessions: 0 };
  }
  const working = statuses.filter((status) => WORKING_STATUSES.has(status)).length;
  return { creating: 0, sessions: working + runningScripts };
}
