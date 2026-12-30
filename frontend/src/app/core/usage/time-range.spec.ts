import { beforeEach, describe, expect, it } from 'vitest';
import { rangeStart, storedRange, storeRange } from './time-range';

describe('rangeStart', () => {
  const today = new Date(2026, 11, 9, 15, 0);

  it('counts today among the days', () => {
    expect(rangeStart('week', today)).toBe('2026-12-03');
    expect(rangeStart('month', today)).toBe('2026-11-10');
    expect(rangeStart('quarter', today)).toBe('2026-09-11');
  });

  it('covers twelve whole months, or every day', () => {
    expect(rangeStart('year', today)).toBe('2026-01-01');
    expect(rangeStart('all', today)).toBe('');
  });
});

describe('storedRange', () => {
  beforeEach(() => localStorage.clear());

  it('remembers the range chosen, and ignores an unknown one', () => {
    expect(storedRange()).toBe('month');
    storeRange('quarter');
    expect(storedRange()).toBe('quarter');
    localStorage.setItem('overdrive.token-usage.range', 'century');
    expect(storedRange()).toBe('month');
  });
});
