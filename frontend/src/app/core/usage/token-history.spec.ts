import { describe, expect, it } from 'vitest';
import type { DayUsage } from '@backend/features/usage';
import { folderName, modelsOf, periodsOf, sharesOf, toolName } from './token-history';
import { rangeStart } from './time-range';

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
      'month',
      today,
    );
    expect(periods).toHaveLength(30);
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
      'all',
      today,
    );
    expect(periods.map((period) => [period.key, period.total])).toEqual([
      ['2026-09', 1],
      ['2026-10', 0],
      ['2026-11', 0],
      ['2026-12', 6],
    ]);
  });

  it('shows the twelve months of a year, even those without tokens', () => {
    const periods = periodsOf([usage('2026-12-01', 'opus', 2)], 'year', today);
    expect(periods).toHaveLength(12);
    expect(periods[0]).toMatchObject({ key: '2026-01', total: 0 });
    expect(periods.at(-1)).toMatchObject({ key: '2026-12', total: 2 });
  });

  it('has no month without any token', () => {
    expect(periodsOf([], 'all', today)).toEqual([]);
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
    expect(modelsOf(days, rangeStart('month', today))).toEqual([
      { model: 'opus', total: 20, apiCost: 2 },
      { model: 'haiku', total: 5, apiCost: 0 },
    ]);
    expect(modelsOf(days, rangeStart('all', today))[0]).toMatchObject({
      model: 'haiku',
      total: 105,
    });
  });
});

describe('sharesOf', () => {
  it('adds up each key since a day, the most used first, its calls with it', () => {
    const shares = sharesOf(
      [
        { day: '2026-11-01', key: 'Bash', total: 1000, apiCost: 1, calls: 9 },
        { day: '2026-12-01', key: 'Read', total: 10, apiCost: 0.1, calls: 2 },
        { day: '2026-12-02', key: 'Bash', total: 30, apiCost: 0.3, calls: 1 },
        { day: '2026-12-03', key: 'Bash', total: 5, apiCost: 0.05 },
        { day: '2026-12-03', key: 'Grep', total: 0, apiCost: 0 },
      ],
      '2026-11-10',
    );

    expect(shares).toEqual([
      { key: 'Bash', total: 35, apiCost: 0.35, calls: 1 },
      { key: 'Read', total: 10, apiCost: 0.1, calls: 2 },
    ]);
  });
});

describe('toolName', () => {
  it('shows an MCP tool by its server and its name', () => {
    expect(toolName('mcp__github__create_issue')).toBe('github · create_issue');
    expect(toolName('Bash')).toBe('Bash');
  });
});

describe('folderName', () => {
  it('keeps the last folder of a path', () => {
    expect(folderName('/Users/someone/dev/overdrive/')).toBe('overdrive');
    expect(folderName('C:\\work\\app')).toBe('app');
  });
});
