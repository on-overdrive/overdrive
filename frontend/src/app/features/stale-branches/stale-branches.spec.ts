import { describe, expect, it } from 'vitest';
import type { StaleBranch } from '@backend/features/sourcecontrol';
import {
  branchKey,
  branchLabel,
  DEFAULT_STALE_DAYS,
  hasNewStaleBranch,
  readDays,
} from './stale-branches';

function branch(name: string, remote = ''): StaleBranch {
  return { name, remote, lastCommitAt: '2026-09-01T10:00:00Z', merged: true };
}

describe('branchKey', () => {
  it('tells a local branch from the remote one of the same name', () => {
    expect(branchKey('project', branch('feature'))).not.toBe(
      branchKey('project', branch('feature', 'origin')),
    );
  });
});

describe('branchLabel', () => {
  it('writes a remote branch with its remote', () => {
    expect(branchLabel(branch('feature', 'origin'))).toBe('origin/feature');
    expect(branchLabel(branch('feature'))).toBe('feature');
  });
});

describe('hasNewStaleBranch', () => {
  const projects = [{ projectId: 'project', branches: [branch('old'), branch('older', 'origin')] }];

  it('finds a branch the user did not keep yet', () => {
    expect(hasNewStaleBranch(projects, new Set([branchKey('project', branch('old'))]))).toBe(true);
  });

  it('stays quiet when every branch was kept', () => {
    const kept = new Set([
      branchKey('project', branch('old')),
      branchKey('project', branch('older', 'origin')),
    ]);
    expect(hasNewStaleBranch(projects, kept)).toBe(false);
  });
});

describe('readDays', () => {
  it('reads a stored number of days', () => {
    expect(readDays('90')).toBe(90);
  });

  it('falls back to the default for nothing or nonsense', () => {
    for (const stored of [null, '', 'abc', '-3', '0', '1.5']) {
      expect(readDays(stored)).toBe(DEFAULT_STALE_DAYS);
    }
  });
});
