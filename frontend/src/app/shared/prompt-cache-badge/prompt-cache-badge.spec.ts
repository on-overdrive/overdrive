import { describe, expect, it } from 'vitest';
import { cacheStage } from './prompt-cache-badge';

const MINUTE = 60_000;

describe('prompt cache stage', () => {
  it.each([
    [55, 60, 'fresh'],
    [30, 60, 'fresh'],
    [29, 60, 'cooling'],
    [12, 60, 'cooling'],
    [11, 60, 'expiring'],
    [4, 5, 'fresh'],
    [2, 5, 'cooling'],
    [0.5, 5, 'expiring'],
  ])('with %s of %s minutes left is %s', (left, lifetime, stage) => {
    expect(cacheStage(left * MINUTE, lifetime)).toBe(stage);
  });
});
