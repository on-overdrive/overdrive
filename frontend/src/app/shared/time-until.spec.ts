import { describe, expect, it } from 'vitest';
import { timeUntil } from './time-until';

describe('timeUntil', () => {
  const now = Date.UTC(2026, 10, 26, 12, 0);

  it('uses the two largest units', () => {
    expect(timeUntil(new Date(now + (3 * 24 + 4) * 3_600_000), now)).toBe('3d 4h');
    expect(timeUntil(new Date(now + 135 * 60_000), now)).toBe('2h 15m');
    expect(timeUntil(new Date(now + 12 * 60_000), now)).toBe('12m');
  });

  it('never goes below zero', () => {
    expect(timeUntil(new Date(now - 1000), now)).toBe('0m');
  });
});
