import { describe, expect, it } from 'vitest';
import { FileChangeStatus, type FileChange } from '@backend/domain';
import { Importance, type Triage } from '@backend/features/codereview';
import { changesFingerprint, orderForReview } from './review-order';

const change = (path: string, additions = 1, deletions = 0): FileChange => ({
  path,
  previousPath: '',
  status: FileChangeStatus.FileChangeStatusModified,
  binary: false,
  additions,
  deletions,
  hunks: [],
});

const triage = (files: [string, Importance][]): Triage => ({
  summary: '',
  files: files.map(([path, importance]) => ({ path, importance, reason: '' })),
  findings: [],
});

describe('orderForReview', () => {
  const changes = [
    change('go.sum'),
    change('notes.md'),
    change('src/payment.go'),
    change('src/a.go'),
  ];

  it('keeps the order of git without a triage', () => {
    expect(orderForReview(changes, undefined).map((file) => file.change.path)).toEqual([
      'go.sum',
      'notes.md',
      'src/payment.go',
      'src/a.go',
    ]);
  });

  it('puts the files to read first on top and unrated ones before simple ones', () => {
    const ordered = orderForReview(
      changes,
      triage([
        ['go.sum', Importance.ImportanceTrivial],
        ['src/payment.go', Importance.ImportanceCritical],
        ['src/a.go', Importance.ImportanceLow],
      ]),
    );

    expect(ordered.map((file) => file.change.path)).toEqual([
      'src/payment.go',
      'notes.md',
      'src/a.go',
      'go.sum',
    ]);
    expect(ordered[0].assessment?.importance).toBe(Importance.ImportanceCritical);
    expect(ordered[1].assessment).toBeUndefined();
  });
});

describe('changesFingerprint', () => {
  it('changes when a file changes, whatever the order of the files', () => {
    const fingerprint = changesFingerprint([change('a', 1), change('b', 2)]);

    expect(changesFingerprint([change('b', 2), change('a', 1)])).toBe(fingerprint);
    expect(changesFingerprint([change('a', 1), change('b', 3)])).not.toBe(fingerprint);
  });
});
