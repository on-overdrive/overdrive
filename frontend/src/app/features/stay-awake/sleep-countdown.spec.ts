import { describe, expect, it } from 'vitest';
import { sleepCountdown } from './sleep-countdown';

describe('sleepCountdown', () => {
  it.each([
    { remaining: 120_000, expected: '2:00' },
    { remaining: 65_000, expected: '1:05' },
    { remaining: 1_200, expected: '0:02' },
    { remaining: 0, expected: '0:00' },
    { remaining: -5_000, expected: '0:00' },
  ])('shows $expected for $remaining ms left', ({ remaining, expected }) => {
    const now = 1_000_000;
    expect(sleepCountdown(now + remaining, now)).toBe(expected);
  });
});
