import { describe, expect, it } from 'vitest';
import { TaskStatus } from '@backend/domain';
import { restartBlockers } from './restart-blockers';

const STATUSES = [
  TaskStatus.TaskStatusCreating,
  TaskStatus.TaskStatusRunning,
  TaskStatus.TaskStatusWaitingForInput,
  TaskStatus.TaskStatusIdle,
];

describe('restartBlockers', () => {
  it('waits only for tasks being created when the sessions survive', () => {
    expect(restartBlockers(STATUSES, 2, true)).toEqual({ creating: 1, sessions: 0 });
  });

  it('waits for the working agents and scripts when they would stop', () => {
    expect(restartBlockers(STATUSES, 2, false)).toEqual({ creating: 0, sessions: 5 });
  });
});
