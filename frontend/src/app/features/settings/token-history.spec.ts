import { describe, expect, it } from 'vitest';
import type { DayUsage } from '@backend/features/usage';
import { DAYS_SHOWN, modelsOf, periodsOf, rangeStart } from './token-history';

const usage = (day: string, model: string, total: number, apiCost = 0): DayUsage => ({
  day,
  model,
  tokens: {
    input: 0,
    output: 0,
    cacheCreation: 0,
    cacheRead: 0,
    total,
    apiCost,
    unpricedTokens: 0,
  },
});

const today = new Date(2026, 11, 9, 15, 0);

describe('periodsOf', () => {
  it('gives a bar to each of the last days, at zero without tokens', () => {
    const periods = periodsOf(
      [
        usage('2026-12-09', 'opus', 10),
        usage('2026-12-09', 'haiku', 5),
        usage('2026-12-01', 'opus', 3),
      ],
      'days',
      today,
    );
    expect(periods).toHaveLength(DAYS_SHOWN);
    expect(periods.at(-1)).toMatchObject({ key: '2026-12-09', total: 15 });
    expect(periods.find((period) => period.key === '2026-12-01')?.total).toBe(3);
    expect(periods.find((period) => period.key === '2026-12-02')?.total).toBe(0);
  });

  it('adds up each month from the first one with tokens to this one', () => {
    const periods = periodsOf(
      [
        usage('2026-09-20', 'opus', 1),
        usage('2026-12-01', 'opus', 2),
        usage('2026-12-05', 'opus', 4),
      ],
      'months',
      today,
    );
    expect(periods.map((period) => [period.key, period.total])).toEqual([
      ['2026-09', 1],
      ['2026-10', 0],
      ['2026-11', 0],
      ['2026-12', 6],
    ]);
  });

  it('has no month without any token', () => {
    expect(periodsOf([], 'months', today)).toEqual([]);
  });
});

describe('modelsOf', () => {
  it('adds up each model since a day, the most used first', () => {
    const days = [
      usage('2026-10-01', 'haiku', 100),
      usage('2026-12-01', 'opus', 10, 1),
      usage('2026-12-02', 'opus', 10, 1),
      usage('2026-12-02', 'haiku', 5),
    ];
    expect(modelsOf(days, rangeStart('days', today))).toEqual([
      { model: 'opus', total: 20, apiCost: 2 },
      { model: 'haiku', total: 5, apiCost: 0 },
    ]);
    expect(modelsOf(days, rangeStart('months', today))[0]).toMatchObject({
      model: 'haiku',
      total: 105,
    });
  });
});
