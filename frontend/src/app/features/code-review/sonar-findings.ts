import { Severity, type Finding } from '@backend/features/codereview';
import type { SonarIssue } from '@backend/features/reviews';

/** The severity of a finding for each type of Sonar issue. */
const SEVERITY_OF_TYPE: Record<string, Severity> = {
  BUG: Severity.SeverityBug,
  VULNERABILITY: Severity.SeverityRisk,
  SECURITY_HOTSPOT: Severity.SeverityRisk,
  CODE_SMELL: Severity.SeveritySuggestion,
};

/** Issues told to the agent in one message, so a long list stays readable. */
const MESSAGE_MAXIMUM_ISSUES = 100;

const SONAR_INTRODUCTION =
  'Sonar found these issues on your changes. Fix each one, or tell me why it should stay, then commit and push.';

/** The issues on a line of a file, as findings the review shows and visits. */
export function sonarFindings(issues: readonly SonarIssue[]): Finding[] {
  return issues
    .filter((issue) => issue.path !== '')
    .map((issue) => ({
      path: issue.path,
      line: issue.line,
      severity: SEVERITY_OF_TYPE[issue.type] ?? Severity.SeveritySuggestion,
      title: issue.message,
      detail: `${capitalized(issue.severity)} · ${issue.rule}`,
    }));
}

/** Writes the issues as one message for the agent, in the order of the files. */
export function composeSonarMessage(issues: readonly SonarIssue[], address: string): string {
  const ordered = [...issues].sort(
    (first, second) => first.path.localeCompare(second.path) || first.line - second.line,
  );
  const kept = ordered.slice(0, MESSAGE_MAXIMUM_ISSUES);
  const items = kept.map(
    (issue, index) =>
      `${index + 1}. ${location(issue)} [${issue.type} ${issue.severity}, ${issue.rule}]\n${issue.message}`,
  );
  const rest = ordered.length - kept.length;
  const closing = [
    rest > 0 ? `And ${rest} more: fix these first.` : '',
    address ? `All the issues: ${address}` : '',
  ].filter(Boolean);
  return [SONAR_INTRODUCTION, ...items, ...closing].join('\n\n');
}

function location(issue: SonarIssue): string {
  if (issue.path === '') {
    return 'The whole project';
  }
  return issue.line > 0 ? `${issue.path}:${issue.line}` : issue.path;
}

function capitalized(text: string): string {
  const lower = text.toLowerCase();
  return lower.charAt(0).toUpperCase() + lower.slice(1);
}
