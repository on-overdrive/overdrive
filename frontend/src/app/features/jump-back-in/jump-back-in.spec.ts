import { describe, expect, it } from 'vitest';
import { TaskKind, TaskStatus, type Task } from '@backend/domain';
import {
  INACTIVITY_THRESHOLD_MILLISECONDS,
  RECENT_TASKS_LIMIT,
  recentTasks,
  wasAway,
} from './jump-back-in';

function task(id: string, updatedAt: string, overrides: Partial<Task> = {}): Task {
  return {
    id,
    projectId: 'project',
    kind: TaskKind.TaskKindWorktree,
    title: id,
    branch: id,
    worktreePath: '',
    startPoint: '',
    providerIdentifier: 'claude',
    contextProfileIdentifier: '',
    leadTaskId: '',
    leadTerminalId: '',
    status: TaskStatus.TaskStatusIdle,
    createdAt: updatedAt,
    updatedAt,
    ...overrides,
  };
}

const notABot = (): boolean => false;

describe('wasAway', () => {
  const now = Date.parse('2026-12-15T18:00:00Z');

  it('offers the tasks after six hours away', () => {
    expect(wasAway(now - INACTIVITY_THRESHOLD_MILLISECONDS, now)).toBe(true);
  });

  it('offers nothing after a shorter break', () => {
    expect(wasAway(now - INACTIVITY_THRESHOLD_MILLISECONDS + 1, now)).toBe(false);
  });

  it('offers nothing on the very first launch', () => {
    expect(wasAway(undefined, now)).toBe(false);
  });
});

describe('recentTasks', () => {
  it('puts the latest tasks first', () => {
    const tasks = [
      task('old', '2026-12-10T10:00:00Z'),
      task('new', '2026-12-14T10:00:00Z'),
      task('middle', '2026-12-12T10:00:00Z'),
    ];
    expect(recentTasks(tasks, notABot).map(({ id }) => id)).toEqual(['new', 'middle', 'old']);
  });

  it('leaves out the tasks without an agent, being created or run by a bot', () => {
    const tasks = [
      task('kept', '2026-12-14T10:00:00Z'),
      task('main', '2026-12-14T10:00:00Z', {
        kind: TaskKind.TaskKindMain,
        providerIdentifier: '',
      }),
      task('creating', '2026-12-14T10:00:00Z', { status: TaskStatus.TaskStatusCreating }),
      task('bot', '2026-12-14T10:00:00Z'),
    ];
    expect(recentTasks(tasks, (taskId) => taskId === 'bot').map(({ id }) => id)).toEqual(['kept']);
  });

  it('offers a few tasks at most', () => {
    const tasks = Array.from({ length: RECENT_TASKS_LIMIT + 3 }, (_, position) =>
      task(`task-${position}`, `2026-12-0${position + 1}T10:00:00Z`),
    );
    expect(recentTasks(tasks, notABot)).toHaveLength(RECENT_TASKS_LIMIT);
  });
});
