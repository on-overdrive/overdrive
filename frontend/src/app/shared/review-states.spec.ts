import { describe, expect, it } from 'vitest';
import type { Build } from '@backend/features/reviews';
import { buildLook, worstBuildStatus } from './review-states';

function buildWith(status: string): Build {
  return { provider: 'github', name: 'Checks', status, summary: '', url: '', canRestart: false };
}

describe('worstBuildStatus', () => {
  it('picks a failure over anything else', () => {
    expect(worstBuildStatus(['passing', 'failing', 'running'].map(buildWith))).toBe('failing');
  });

  it('ignores branches never built', () => {
    expect(worstBuildStatus([buildWith('none')])).toBeUndefined();
    expect(worstBuildStatus([buildWith('none'), buildWith('passing')])).toBe('passing');
  });

  it('shows an unknown state as not built', () => {
    expect(buildLook('exploded').label).toBe('Not built');
  });
});
