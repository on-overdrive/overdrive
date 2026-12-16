import { describe, expect, it } from 'vitest';
import type { DayUsage } from '@backend/features/usage';
import { cacheEfficiencyOf } from './token-cache';

const usage = (day: string, input: number, cacheCreation: number, cacheRead: number): DayUsage => ({
  day,
  model: 'opus',
  tokens: {
    input,
    output: 1000,
    cacheCreation,
    cacheRead,
    total: 0,
    apiCost: 0,
    unpricedTokens: 0,
  },
});

describe('cacheEfficiencyOf', () => {
  it('compares what the cache held to every token sent, without the answers', () => {
    const days = [usage('2026-12-01', 5, 15, 80), usage('2026-12-02', 0, 20, 80)];
    expect(cacheEfficiencyOf(days, '')).toEqual({ sent: 200, read: 160, share: 0.8 });
  });

  it('leaves out the days before the range', () => {
    const days = [usage('2026-11-01', 100, 0, 0), usage('2026-12-02', 0, 20, 80)];
    expect(cacheEfficiencyOf(days, '2026-12-01').share).toBe(0.8);
  });

  it('is zero without any token', () => {
    expect(cacheEfficiencyOf([], '').share).toBe(0);
  });
});
