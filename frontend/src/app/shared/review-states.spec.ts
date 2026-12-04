import { describe, expect, it } from 'vitest';
import { buildLook } from './review-states';

describe('buildLook', () => {
  it('shows an unknown state as not built', () => {
    expect(buildLook('exploded').label).toBe('Not built');
  });
});
