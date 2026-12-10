import { describe, expect, it } from 'vitest';
import { FileChangeStatus, type FileChange } from '@backend/domain';
import type { Triage } from '@backend/features/codereview';
import { changedSince, fingerprintFiles, keepRecent, type RememberedTriage } from './triage-memory';

function change(path: string, additions: number): FileChange {
  return {
    path,
    previousPath: '',
    status: FileChangeStatus.FileChangeStatusModified,
    binary: false,
    additions,
    deletions: 0,
    hunks: [],
  };
}

describe('changedSince', () => {
  const read = [change('a.ts', 1), change('b.ts', 2)];
  const files = fingerprintFiles(read);

  it('finds nothing while the diff is the one read', () => {
    expect(changedSince(files, [change('a.ts', 1), change('b.ts', 2)]).size).toBe(0);
  });

  it('finds the files modified, added or gone since', () => {
    expect([...changedSince(files, [change('a.ts', 3), change('c.ts', 1)])].sort()).toEqual([
      'a.ts',
      'b.ts',
      'c.ts',
    ]);
  });

  it('says nothing of a diff not read yet', () => {
    expect(changedSince(files, []).size).toBe(0);
  });
});

describe('keepRecent', () => {
  it('keeps the tasks analysed last', () => {
    const remembered: Record<string, RememberedTriage> = {};
    for (let index = 0; index < 40; index++) {
      remembered[`task-${index}`] = { triage: {} as Triage, analysedAt: index, files: {} };
    }
    const kept = keepRecent(remembered);
    expect(Object.keys(kept)).toHaveLength(30);
    expect(kept['task-39']).toBeDefined();
    expect(kept['task-0']).toBeUndefined();
  });
});
