import { describe, expect, it } from 'vitest';
import { usagePace, type PaceProjection } from './usage-pace';

describe('usagePace', () => {
  it.each<{ used: number; projection?: PaceProjection; expected: string; why: string }>([
    {
      used: 31,
      projection: { percentageAtReset: 78 },
      expected: 'safe',
      why: 'a burst early in the week still ends under the limit',
    },
    { used: 45, projection: { percentageAtReset: 90 }, expected: 'tight', why: 'ends near 90%' },
    {
      used: 60,
      projection: { limitAt: '2026-12-05T15:00:00Z', percentageAtReset: 100 },
      expected: 'over',
      why: 'the limit falls before the reset',
    },
    { used: 100, projection: { percentageAtReset: 100 }, expected: 'over', why: 'reached' },
    { used: 40, expected: 'safe', why: 'without history, the share used decides' },
    { used: 88, expected: 'tight', why: 'without history, a high share is close' },
  ])('is $expected: $why', ({ used, projection, expected }) => {
    expect(usagePace(used, projection)).toBe(expected);
  });
});
