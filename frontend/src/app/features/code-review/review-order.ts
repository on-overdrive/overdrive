import type { FileChange } from '@backend/domain';
import { Importance, type FileAssessment, type Triage } from '@backend/features/codereview';

/** A changed file with what the triage says of it, if it rated it. */
export interface ReviewFile {
  change: FileChange;
  assessment?: FileAssessment;
}

/** Files the triage left unrated sit between ordinary and simple ones. */
const UNRATED_RANK = 2.5;

const IMPORTANCE_RANK: Record<string, number> = {
  [Importance.ImportanceCritical]: 0,
  [Importance.ImportanceHigh]: 1,
  [Importance.ImportanceMedium]: 2,
  [Importance.ImportanceLow]: 3,
  [Importance.ImportanceTrivial]: 4,
};

/** The changed files, the ones to read first on top once a triage rated them. */
export function orderForReview(changes: FileChange[], triage: Triage | undefined): ReviewFile[] {
  const assessments = new Map((triage?.files ?? []).map((file) => [file.path, file]));
  const files = changes.map((change) => ({ change, assessment: assessments.get(change.path) }));
  if (!triage) {
    return files;
  }
  const rank = (file: ReviewFile) =>
    file.assessment ? (IMPORTANCE_RANK[file.assessment.importance] ?? UNRATED_RANK) : UNRATED_RANK;
  return files.sort((first, second) => rank(first) - rank(second));
}

/** Tells whether the changes moved since a triage read them. */
export function changesFingerprint(changes: FileChange[]): string {
  return changes
    .map((change) => `${change.path}:${change.additions}:${change.deletions}`)
    .sort()
    .join('|');
}
