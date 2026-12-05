import { describe, expect, it } from 'vitest';
import { FIVE_HOUR_WINDOW_MILLISECONDS, usagePace } from './usage-pace';

const NOW = Date.UTC(2026, 11, 5, 12);
const HOUR = 60 * 60 * 1000;

/** The reset of a five hour window, the given hours from now. */
function resetIn(hours: number): Date {
  return new Date(NOW + hours * HOUR);
}

describe('usagePace', () => {
  it.each([
    { used: 20, hoursLeft: 2.5, expected: 'safe', why: '20% halfway ends near 40%' },
    { used: 45, hoursLeft: 2.5, expected: 'tight', why: '45% halfway ends near 90%' },
    { used: 60, hoursLeft: 2.5, expected: 'over', why: '60% halfway ends past the limit' },
    { used: 90, hoursLeft: 0.25, expected: 'tight', why: 'close to the reset, the pace holds' },
    { used: 100, hoursLeft: 4, expected: 'over', why: 'the limit is reached' },
    {
      used: 5,
      hoursLeft: 4.95,
      expected: 'safe',
      why: 'a few minutes in, the pace is not trusted yet',
    },
  ])('is $expected: $why', ({ used, hoursLeft, expected }) => {
    expect(usagePace(used, resetIn(hoursLeft), FIVE_HOUR_WINDOW_MILLISECONDS, NOW)).toBe(expected);
  });
});
