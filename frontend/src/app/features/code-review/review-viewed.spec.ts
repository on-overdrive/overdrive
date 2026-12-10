import { describe, expect, it } from 'vitest';
import { DiffLineKind, FileChangeStatus, type DiffLine, type FileChange } from '@backend/domain';
import { diffFingerprint, isFolded } from './review-viewed';

function line(kind: DiffLineKind, content: string, number: number): DiffLine {
  return {
    kind,
    content,
    oldNumber: number,
    newNumber: number,
    noNewlineAtEndOld: false,
    noNewlineAtEndNew: false,
  };
}

function change(added: string, start = 1, context = 'same'): FileChange {
  return {
    path: 'src/main.go',
    previousPath: '',
    status: FileChangeStatus.FileChangeStatusModified,
    binary: false,
    additions: 1,
    deletions: 0,
    hunks: [
      {
        header: `@@ -${start} +${start} @@`,
        oldStart: start,
        oldLines: 1,
        newStart: start,
        newLines: 2,
        lines: [
          line(DiffLineKind.DiffLineKindContext, context, start),
          line(DiffLineKind.DiffLineKindAddition, added, start + 1),
        ],
      },
    ],
  };
}

describe('diffFingerprint', () => {
  it('stays the same for the same changed lines, wherever they sit', () => {
    expect(diffFingerprint(change('+a'))).toBe(diffFingerprint(change('+a', 40, 'other')));
  });

  it('changes when a changed line does, even with as many lines', () => {
    expect(diffFingerprint(change('a'))).not.toBe(diffFingerprint(change('b')));
  });
});

describe('isFolded', () => {
  it('folds a viewed file and shows the others, without a choice', () => {
    expect(isFolded(undefined, true)).toBe(true);
    expect(isFolded(undefined, false)).toBe(false);
  });

  it('keeps a choice while the file stays as viewed as it was', () => {
    expect(isFolded({ collapsed: false, viewed: true }, true)).toBe(false);
    expect(isFolded({ collapsed: true, viewed: false }, false)).toBe(true);
  });

  it('forgets a choice once the file is marked, unmarked or changes', () => {
    // Unfolded to show a finding, then marked as viewed: it folds.
    expect(isFolded({ collapsed: false, viewed: false }, true)).toBe(true);
    // Folded by hand while viewed, then its changes moved: it shows.
    expect(isFolded({ collapsed: true, viewed: true }, false)).toBe(false);
  });
});
