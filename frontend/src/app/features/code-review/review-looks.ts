import { Importance, Severity } from '@backend/features/codereview';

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
