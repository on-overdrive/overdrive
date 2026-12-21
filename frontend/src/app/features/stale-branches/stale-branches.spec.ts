import { describe, expect, it } from 'vitest';
import type { StaleBranch } from '@backend/features/sourcecontrol';
import {
  branchKey,
  branchLabel,
  cleanPattern,
  copiesRisk,
  DEFAULT_STALE_DAYS,
  filterBranches,
  groupCopies,
  hasNewStaleBranch,
  latestCopy,
  matchesPattern,
  needsReview,
  NO_FILTER,
  readDays,
  riskOf,
  summarize,
} from './stale-branches';

function branch(name: string, remote = '', changes: Partial<StaleBranch> = {}): StaleBranch {
  return {
    name,
    remote,
    lastCommitAt: '2026-09-01T10:00:00Z',
    commit: 'abc1234',
    author: 'Ada',
    subject: 'Fix the build',
    merged: true,
    onlyHere: false,
    ...changes,
  };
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
  it('is true only for a branch not offered yet', () => {
    const projects = [{ projectId: 'p', branches: [branch('a')] }];
    expect(hasNewStaleBranch(projects, new Set())).toBe(true);
    expect(hasNewStaleBranch(projects, new Set([branchKey('p', branch('a'))]))).toBe(false);
  });
});

describe('readDays', () => {
  it('falls back to the default for anything but a positive whole number', () => {
    expect(readDays('60')).toBe(60);
    expect(readDays(null)).toBe(DEFAULT_STALE_DAYS);
    expect(readDays('-3')).toBe(DEFAULT_STALE_DAYS);
    expect(readDays('abc')).toBe(DEFAULT_STALE_DAYS);
  });
});

describe('matchesPattern', () => {
  it('reads a star as any characters, slashes included, like the backend', () => {
    expect(matchesPattern('release/*', 'release/2026/q4')).toBe(true);
    expect(matchesPattern('release/*', 'prerelease/1')).toBe(false);
    expect(matchesPattern('a.b', 'axb')).toBe(false);
    expect(matchesPattern(' ', 'x')).toBe(false);
  });
});

describe('cleanPattern', () => {
  it('drops spaces and outer slashes', () => {
    expect(cleanPattern('  release / * ')).toBe('release/*');
    expect(cleanPattern('/staging/')).toBe('staging');
    expect(cleanPattern('   ')).toBe('');
  });
});

describe('riskOf', () => {
  it('tells what deleting a branch loses', () => {
    expect(riskOf(branch('a'))).toBe('merged');
    expect(riskOf(branch('a', '', { merged: false }))).toBe('keptElsewhere');
    expect(riskOf(branch('a', '', { merged: false, onlyHere: true }))).toBe('onlyCopy');
  });
});

describe('filterBranches', () => {
  const projects = [
    {
      projectId: 'api',
      branches: [
        branch('feature/login'),
        branch('spike', 'origin', { merged: false, author: 'Grace' }),
      ],
    },
    { projectId: 'web', branches: [branch('old-ui', '', { subject: 'Try the new theme' })] },
  ];

  it('filters on the name, the message and the author', () => {
    expect(filterBranches(projects, { ...NO_FILTER, query: 'LOGIN' })[0]!.branches).toHaveLength(1);
    expect(filterBranches(projects, { ...NO_FILTER, query: 'theme' })[0]!.projectId).toBe('web');
    expect(filterBranches(projects, { ...NO_FILTER, query: 'grace' })[0]!.branches[0]!.name).toBe(
      'spike',
    );
  });

  it('filters on merged, location and project, and drops projects left empty', () => {
    expect(filterBranches(projects, { ...NO_FILTER, status: 'unmerged' })).toHaveLength(1);
    expect(filterBranches(projects, { ...NO_FILTER, location: 'local' })).toHaveLength(2);
    expect(filterBranches(projects, { ...NO_FILTER, location: 'remote' })).toHaveLength(1);
    expect(filterBranches(projects, { ...NO_FILTER, projectId: 'web' })).toHaveLength(1);
  });
});

describe('needsReview and summarize', () => {
  it('deletes merged local branches at once and reviews anything else', () => {
    expect(needsReview([{ projectId: 'p', branch: branch('a') }])).toBe(false);
    expect(needsReview([{ projectId: 'p', branch: branch('a', 'origin') }])).toBe(true);
    expect(needsReview([{ projectId: 'p', branch: branch('a', '', { merged: false }) }])).toBe(
      true,
    );
  });

  it('counts what a deletion loses', () => {
    const summary = summarize([
      { projectId: 'p', branch: branch('a') },
      { projectId: 'p', branch: branch('b', '', { merged: false }) },
      { projectId: 'p', branch: branch('c', 'origin', { merged: false, onlyHere: true }) },
    ]);
    expect(summary.merged).toBe(1);
    expect(summary.keptElsewhere).toBe(1);
    expect(summary.onlyCopy.map(({ branch }) => branch.name)).toEqual(['c']);
    expect(summary.remote.map(({ branch }) => branch.name)).toEqual(['c']);
  });

  it('counts a pushed branch as lost when its remote copy goes too', () => {
    const local = { projectId: 'p', branch: branch('a', '', { merged: false }) };
    const remote = { projectId: 'p', branch: branch('a', 'origin', { merged: false }) };
    expect(summarize([local]).onlyCopy).toEqual([]);
    expect(summarize([local, remote]).onlyCopy).toEqual([local, remote]);
    expect(summarize([local, { ...remote, projectId: 'q' }]).onlyCopy).toEqual([]);
  });
});

describe('groupCopies', () => {
  it('gathers the local and remote copies of a name, local first', () => {
    const groups = groupCopies([branch('a', 'origin'), branch('b'), branch('a')]);
    expect(groups.map(({ name }) => name)).toEqual(['a', 'b']);
    expect(groups[0]!.copies.map(({ remote }) => remote)).toEqual(['', 'origin']);
  });

  it('shows the latest commit of the copies', () => {
    const latest = branch('a', 'origin', {
      lastCommitAt: '2026-10-01T10:00:00Z',
      subject: 'Later',
    });
    expect(latestCopy({ name: 'a', copies: [branch('a'), latest] }).subject).toBe('Later');
  });
});

describe('copiesRisk', () => {
  it('tells what deleting every copy loses', () => {
    const unmerged = { merged: false };
    expect(copiesRisk({ name: 'a', copies: [branch('a'), branch('a', 'origin')] })).toBe('merged');
    expect(copiesRisk({ name: 'a', copies: [branch('a', '', unmerged)] })).toBe('keptElsewhere');
    expect(
      copiesRisk({
        name: 'a',
        copies: [branch('a', '', unmerged), branch('a', 'origin', unmerged)],
      }),
    ).toBe('onlyCopy');
  });
});
