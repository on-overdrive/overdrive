import { describe, expect, it } from 'vitest';
import { TaskStatus } from '@backend/domain';
import { agentMarks } from './agent-marks';

const {
  TaskStatusCompleted: completed,
  TaskStatusCreating: creating,
  TaskStatusIdle: idle,
  TaskStatusRunning: running,
  TaskStatusWaitingForInput: waiting,
} = TaskStatus;

describe('agentMarks', () => {
  it('keeps the agents at work beside the one that asks something', () => {
    expect(
      agentMarks(waiting, ['a', 'b', 'c', 'd'], { a: running, b: waiting, c: running }),
    ).toEqual([
      { status: waiting, count: 1 },
      { status: running, count: 2 },
      { status: idle, count: 1 },
    ]);
  });

  it('counts an agent without a tab only while it has something to tell', () => {
    expect(agentMarks(running, ['a'], { a: idle, closed: idle, other: running })).toEqual([
      { status: running, count: 1 },
      { status: idle, count: 1 },
    ]);
  });

  it('shows the status of the task when its agents tell nothing', () => {
    expect(agentMarks(creating, ['a', 'b'], {})).toEqual([{ status: creating, count: 1 }]);
    expect(agentMarks(idle, [], {})).toEqual([{ status: idle, count: 1 }]);
    expect(agentMarks(completed, ['a', 'b'], {})).toEqual([
      { status: completed, count: 1 },
      { status: idle, count: 1 },
    ]);
  });
});
