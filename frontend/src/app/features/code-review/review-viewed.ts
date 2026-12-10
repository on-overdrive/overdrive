import type { FileChange } from '@backend/domain';

/** The fingerprints computed, kept as long as their change is. */
const FINGERPRINTS = new WeakMap<FileChange, string>();

/**
 * A short fingerprint of what a file's diff changes: its added and removed
 * lines, not where they sit, so an edit elsewhere that only shifts the line
 * numbers keeps it. A file marked as viewed, or analysed, shows as changed
 * once its fingerprint differs from the one recorded.
 */
export function diffFingerprint(change: FileChange): string {
  const known = FINGERPRINTS.get(change);
  if (known !== undefined) {
    return known;
  }
  // FNV-1a over the changed lines, enough to tell two versions of a diff apart.
  let hash = 0x811c9dc5;
  const add = (text: string): void => {
    for (let index = 0; index < text.length; index++) {
      hash ^= text.charCodeAt(index);
      hash = Math.imul(hash, 0x01000193);
    }
  };
  add(`${change.status}:${change.previousPath}\n`);
  for (const hunk of change.hunks ?? []) {
    for (const line of hunk.lines ?? []) {
      if (line.kind !== 'context') {
        add(`${line.kind}:${line.content}\n`);
      }
    }
  }
  const fingerprint = `${change.additions}:${change.deletions}:${(hash >>> 0).toString(36)}`;
  FINGERPRINTS.set(change, fingerprint);
  return fingerprint;
}

/** A file folded or unfolded by hand, or unfolded to show a line of it. */
export interface FoldChoice {
  collapsed: boolean;
  /** Whether the file was viewed when the choice was made. */
  viewed: boolean;
}

/**
 * Whether a file shows folded: a viewed file folds by default, and a choice
 * holds until the file is marked, unmarked, or its changes move.
 */
export function isFolded(choice: FoldChoice | undefined, viewed: boolean): boolean {
  return choice !== undefined && choice.viewed === viewed ? choice.collapsed : viewed;
}
