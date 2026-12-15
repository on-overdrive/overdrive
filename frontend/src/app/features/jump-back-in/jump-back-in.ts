import { TaskStatus, type Task } from '@backend/domain';

/** How long without using Overdrive before it offers to jump back in. */
export const INACTIVITY_THRESHOLD_MILLISECONDS = 6 * 60 * 60 * 1000;

/** The most tasks the panel offers to resume. */
export const RECENT_TASKS_LIMIT = 5;

/** Whether the user was away long enough to be offered their tasks again. */
export function wasAway(lastActivity: number | undefined, now: number): boolean {
  return lastActivity !== undefined && now - lastActivity >= INACTIVITY_THRESHOLD_MILLISECONDS;
}

/**
 * The tasks worth resuming, latest first: those with an agent, ready to
 * work, apart from the ones that bots run.
 */
export function recentTasks(tasks: Task[], isBotTask: (taskId: string) => boolean): Task[] {
  return tasks
    .filter(
      (task) =>
        task.providerIdentifier !== '' &&
        task.status !== TaskStatus.TaskStatusCreating &&
        !isBotTask(task.id),
    )
    .sort((first, second) => Date.parse(second.updatedAt) - Date.parse(first.updatedAt))
    .slice(0, RECENT_TASKS_LIMIT);
}
