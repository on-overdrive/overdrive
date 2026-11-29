import { TaskStatus, type Task } from '@backend/domain';

/** The status each task had when the user last looked at it. */
export type SeenStatuses = Record<string, TaskStatus>;

const ATTENTION_STATUSES: TaskStatus[] = [
  TaskStatus.TaskStatusWaitingForInput,
  TaskStatus.TaskStatusCompleted,
  TaskStatus.TaskStatusFailed,
];

/** The tasks that ask something, finished or failed since the user looked. */
export function tasksNeedingAttention(tasks: Task[], seen: SeenStatuses): Task[] {
  return tasks.filter(
    (task) => ATTENTION_STATUSES.includes(task.status) && seen[task.id] !== task.status,
  );
}

/** Forgets what was seen of a task once its status moved on. */
export function forgetChanged(
  seen: SeenStatuses,
  taskId: string,
  status: TaskStatus,
): SeenStatuses {
  if (!(taskId in seen) || seen[taskId] === status) {
    return seen;
  }
  const { [taskId]: _, ...others } = seen;
  return others;
}
