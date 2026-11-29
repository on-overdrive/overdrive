import { describe, expect, it } from 'vitest';
import { TaskStatus, type Task } from '@backend/domain';
import { forgetChanged, tasksNeedingAttention } from './attention';

const WAITING = TaskStatus.TaskStatusWaitingForInput;
const tasks = [{ id: 'asking', status: WAITING }] as Task[];

describe('attention', () => {
  it('drops a task once the user looked at it', () => {
    expect(tasksNeedingAttention(tasks, {})).toHaveLength(1);
    expect(tasksNeedingAttention(tasks, { asking: WAITING })).toHaveLength(0);
  });

  it('counts it again after it worked and asks anew', () => {
    const seen = forgetChanged({ asking: WAITING }, 'asking', TaskStatus.TaskStatusRunning);

    expect(tasksNeedingAttention(tasks, seen)).toHaveLength(1);
  });
});
