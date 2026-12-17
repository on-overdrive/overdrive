import { describe, expect, it } from 'vitest';
import { TaskKind, TaskStatus, type Task } from '@backend/domain';
import type { Review } from '@backend/features/reviews';
import { mergedAt, STALE_AFTER_MILLISECONDS, staleTasks } from './stale-worktrees';

const noBaseBranch = (): string => '';

const NOW = Date.parse('2026-12-15T18:00:00Z');

function task(id: string, kind = TaskKind.TaskKindWorktree): Task {
  return {
    id,
    projectId: 'project',
    kind,
    title: id,
    branch: id,
    worktreePath: `/worktrees/${id}`,
    startPoint: '',
    providerIdentifier: 'claude',
    contextProfileIdentifier: '',
    leadTaskId: '',
    leadTerminalId: '',
    status: TaskStatus.TaskStatusIdle,
    createdAt: '2026-12-01T10:00:00Z',
    updatedAt: '2026-12-01T10:00:00Z',
  };
}

function review(state: string, merged = ''): Review {
  return {
    pullRequest: {
      number: 1,
      title: '',
      state,
      url: '',
      baseBranch: 'main',
      author: '',
      mergedAt: merged,
    },
  } as Review;
}

const ago = (milliseconds: number): string => new Date(NOW - milliseconds).toISOString();

describe('mergedAt', () => {
  it('reads when a merged pull request was merged', () => {
    expect(mergedAt(review('merged', '2026-12-14T09:30:00Z'))).toBe(
      Date.parse('2026-12-14T09:30:00Z'),
    );
  });

  it('knows nothing of an open pull request, a missing date or no review', () => {
    expect(mergedAt(review('open'))).toBeUndefined();
    expect(mergedAt(review('merged'))).toBeUndefined();
    expect(mergedAt(review('merged', 'not a date'))).toBeUndefined();
    expect(mergedAt(undefined)).toBeUndefined();
  });
});

describe('staleTasks', () => {
  it('keeps the worktrees merged more than a day ago, the oldest first', () => {
    const reviews: Record<string, Review> = {
      recent: review('merged', ago(STALE_AFTER_MILLISECONDS - 1)),
      day: review('merged', ago(STALE_AFTER_MILLISECONDS)),
      week: review('merged', ago(7 * STALE_AFTER_MILLISECONDS)),
      open: review('open'),
      closed: review('closed'),
    };
    const tasks = ['recent', 'day', 'week', 'open', 'closed', 'unread'].map((id) => task(id));
    expect(staleTasks(tasks, (id) => reviews[id], noBaseBranch, NOW).map(({ id }) => id)).toEqual([
      'week',
      'day',
    ]);
  });

  it('never offers the main workspace of a project', () => {
    const merged = review('merged', ago(2 * STALE_AFTER_MILLISECONDS));
    expect(
      staleTasks([task('feature', TaskKind.TaskKindMain)], () => merged, noBaseBranch, NOW),
    ).toEqual([]);
  });

  it('never offers main, master, develop or the base branch of the project', () => {
    const merged = review('merged', ago(2 * STALE_AFTER_MILLISECONDS));
    const tasks = ['main', 'master', 'develop', 'release', 'feature'].map((id) => task(id));
    expect(
      staleTasks(
        tasks,
        () => merged,
        () => 'release',
        NOW,
      ).map(({ id }) => id),
    ).toEqual(['feature']);
  });
});
