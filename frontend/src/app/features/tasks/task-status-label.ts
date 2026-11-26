import { TaskStatus } from '@backend/domain';

const LABELS: Record<TaskStatus, string> = {
  [TaskStatus.$zero]: '',
  [TaskStatus.TaskStatusCreating]: 'Preparing',
  [TaskStatus.TaskStatusIdle]: 'Idle',
  [TaskStatus.TaskStatusRunning]: 'Working',
  [TaskStatus.TaskStatusWaitingForInput]: 'Needs you',
  [TaskStatus.TaskStatusCompleted]: 'Turn finished',
  [TaskStatus.TaskStatusFailed]: 'Failed',
};

/** The words describing a task status. */
export function taskStatusLabel(status: TaskStatus): string {
  return LABELS[status] ?? status;
}
