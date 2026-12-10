import type { FileChange } from '@backend/domain';
import type { Triage } from '@backend/features/codereview';
import { diffFingerprint } from './review-viewed';

/** An analysis kept for a task, with what it read and when. */
export interface RememberedTriage {
  triage: Triage;
  /** When the analysis ended, in milliseconds since the epoch. */
  analysedAt: number;
  /** The fingerprint of each file it read, by path. */
  files: Record<string, string>;
}

/** How many tasks keep their analysis between launches. */
const REMEMBERED_TASKS = 30;

/** The fingerprints of the files of a diff, by path. */
export function fingerprintFiles(changes: readonly FileChange[]): Record<string, string> {
  return Object.fromEntries(changes.map((change) => [change.path, diffFingerprint(change)]));
}

/**
 * The files changed since an analysis read them: modified again, new, or
 * back to their base. A diff not read yet, empty, says nothing.
 */
export function changedSince(
  files: Readonly<Record<string, string>>,
  changes: readonly FileChange[],
): Set<string> {
  const changed = new Set<string>();
  if (changes.length === 0) {
    return changed;
  }
  for (const change of changes) {
    if (files[change.path] !== diffFingerprint(change)) {
      changed.add(change.path);
    }
  }
  for (const path of Object.keys(files)) {
    if (!changes.some((change) => change.path === path)) {
      changed.add(path);
    }
  }
  return changed;
}

/** The analyses worth keeping: those of the tasks analysed last. */
export function keepRecent(
  remembered: Readonly<Record<string, RememberedTriage>>,
): Record<string, RememberedTriage> {
  return Object.fromEntries(
    Object.entries(remembered)
      .sort(([, first], [, second]) => second.analysedAt - first.analysedAt)
      .slice(0, REMEMBERED_TASKS),
  );
}
