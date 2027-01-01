import { describe, expect, it } from 'vitest';
import { AgentWork } from '@backend/domain';
import type { TaskLabel, TokenHistory } from '@backend/features/usage';
import { mergedTotalOf, taskTotalsOf } from './token-tasks';

const share = (day: string, key: string, apiCost: number) => ({
  day,
  key,
  total: apiCost * 100,
  apiCost,
});

const task = (title: string, mergedAt?: string): TaskLabel => ({
  title,
  main: false,
  pullRequest: mergedAt ? { number: 7, url: '', mergedAt } : null,
});

const history: TokenHistory = {
  days: [],
  projects: [],
  tools: [],
  cacheRebuilds: [],
  readAt: '',
  conversations: [
    share('2026-11-20', 'first', 4),
    share('2026-12-02', 'second', 2),
    share('2026-12-02', 'review', 1),
    share('2026-12-02', 'open', 10),
    share('2026-12-02', 'outside', 50),
  ],
  labels: {
    first: { title: '', project: '', taskId: 'login' },
    second: { title: '', project: '', taskId: 'login' },
    review: { title: '', project: '', taskId: 'reviewer', work: AgentWork.AgentWorkReview },
    open: { title: '', project: '', taskId: 'search' },
    outside: { title: '', project: '' },
  },
  tasks: {
    login: task('Login', '2026-12-03T12:00:00Z'),
    reviewer: task('Review #8', '2026-12-03T12:00:00Z'),
    search: task('Search'),
  },
};

describe('taskTotalsOf', () => {
  it('adds up the conversations of each task, the most used first', () => {
    const totals = taskTotalsOf(history, '');
    expect(totals.map(({ label, apiCost }) => [label.title, apiCost])).toEqual([
      ['Search', 10],
      ['Login', 6],
      ['Review #8', 1],
    ]);
  });

  it('counts only the days of the range', () => {
    expect(taskTotalsOf(history, '2026-12-01').find(({ key }) => key === 'login')?.apiCost).toBe(2);
  });
});

describe('mergedTotalOf', () => {
  it('counts all a merged task cost, without the tasks that reviewed', () => {
    expect(mergedTotalOf(history, '2026-12-01')).toEqual({ count: 1, apiCost: 6 });
  });

  it('leaves out what was merged before the range', () => {
    expect(mergedTotalOf(history, '2026-12-10')).toEqual({ count: 0, apiCost: 0 });
  });
});
