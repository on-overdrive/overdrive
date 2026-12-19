import type { Task } from '@backend/domain';

/** The tasks with the named ones in the given order, in the places they held together; the others stay. */
export function arrangeTasks(tasks: Task[], taskIds: string[]): Task[] {
  const byId = new Map(tasks.map((task) => [task.id, task]));
  const arranged = taskIds.flatMap((taskId) => byId.get(taskId) ?? []);
  const moved = new Set(arranged.map((task) => task.id));
  let next = 0;
  return tasks.map((task) => (moved.has(task.id) ? arranged[next++] : task));
}
