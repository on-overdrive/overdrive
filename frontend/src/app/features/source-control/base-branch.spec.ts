import { describe, expect, it } from 'vitest';
import { baseBranchOf } from './base-branch';

describe('baseBranchOf', () => {
  it('drops the remote of the start point', () => {
    expect(baseBranchOf('origin/develop', 'main')).toBe('develop');
    expect(baseBranchOf('refs/remotes/origin/release/2.0', 'main')).toBe('release/2.0');
  });

  it('keeps a local branch', () => {
    expect(baseBranchOf('develop', 'main')).toBe('develop');
  });

  it('falls back to the base branch for a commit or nothing', () => {
    expect(baseBranchOf('', 'main')).toBe('main');
    expect(baseBranchOf('3f2a9c1', 'main')).toBe('main');
  });
});
