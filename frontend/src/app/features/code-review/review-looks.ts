import { Importance, Severity, type Finding } from '@backend/features/codereview';
import type { IconName } from '@shared/icon/icon';

/** How an importance of the triage shows on a file. */
export const IMPORTANCE_LOOKS: Record<string, { label: string; tone: string }> = {
  [Importance.ImportanceCritical]: { label: 'Critical', tone: 'danger' },
  [Importance.ImportanceHigh]: { label: 'High', tone: 'warning' },
  [Importance.ImportanceMedium]: { label: 'Medium', tone: 'info' },
  [Importance.ImportanceLow]: { label: 'Low', tone: 'muted' },
  [Importance.ImportanceTrivial]: { label: 'Trivial', tone: 'muted' },
};

/** The label of each severity of a finding. */
export const SEVERITY_LABELS: Record<string, string> = {
  [Severity.SeverityBug]: 'Bug',
  [Severity.SeverityRisk]: 'Risk',
  [Severity.SeverityQuestion]: 'Question',
  [Severity.SeveritySuggestion]: 'Suggestion',
};

/** The icon of each severity of a finding. */
export const SEVERITY_ICONS: Record<string, IconName> = {
  [Severity.SeverityBug]: 'bug',
  [Severity.SeverityRisk]: 'warning',
  [Severity.SeverityQuestion]: 'question',
  [Severity.SeveritySuggestion]: 'idea',
};

/** The severities from the one to read first. */
export const SEVERITY_ORDER: string[] = [
  Severity.SeverityBug,
  Severity.SeverityRisk,
  Severity.SeverityQuestion,
  Severity.SeveritySuggestion,
];

function severityRank(severity: string): number {
  const rank = SEVERITY_ORDER.indexOf(severity);
  return rank < 0 ? SEVERITY_ORDER.length : rank;
}

/** The findings sorted by type, bugs first, then by file and line. */
export function sortFindings(findings: readonly Finding[]): Finding[] {
  return [...findings].sort(
    (first, second) =>
      severityRank(first.severity) - severityRank(second.severity) ||
      first.path.localeCompare(second.path) ||
      first.line - second.line,
  );
}

/** How many findings of each severity there are, in the order to read them. */
export function countBySeverity(
  findings: readonly Finding[],
): { severity: string; count: number }[] {
  const counts = new Map<string, number>();
  for (const finding of findings) {
    counts.set(finding.severity, (counts.get(finding.severity) ?? 0) + 1);
  }
  return [...counts.entries()]
    .map(([severity, count]) => ({ severity, count }))
    .sort((first, second) => severityRank(first.severity) - severityRank(second.severity));
}
