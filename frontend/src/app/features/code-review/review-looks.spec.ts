import { describe, expect, it } from 'vitest';
import { Severity, type Finding } from '@backend/features/codereview';
import { countBySeverity, sortFindings } from './review-looks';

function finding(severity: Severity, path: string, line: number): Finding {
  return { severity, path, line, title: '', detail: '' };
}

describe('sortFindings', () => {
  it('puts bugs first, then risks, questions and suggestions, each by file and line', () => {
    const sorted = sortFindings([
      finding(Severity.SeveritySuggestion, 'a.ts', 1),
      finding(Severity.SeverityRisk, 'b.ts', 9),
      finding(Severity.SeverityBug, 'z.ts', 3),
      finding(Severity.SeverityRisk, 'b.ts', 2),
      finding(Severity.SeverityQuestion, 'a.ts', 5),
    ]);
    expect(sorted.map((entry) => `${entry.severity}:${entry.path}:${entry.line}`)).toEqual([
      'bug:z.ts:3',
      'risk:b.ts:2',
      'risk:b.ts:9',
      'question:a.ts:5',
      'suggestion:a.ts:1',
    ]);
  });
});

describe('countBySeverity', () => {
  it('counts the findings of each severity present, in reading order', () => {
    expect(
      countBySeverity([
        finding(Severity.SeveritySuggestion, 'a.ts', 1),
        finding(Severity.SeverityBug, 'a.ts', 2),
        finding(Severity.SeveritySuggestion, 'b.ts', 1),
      ]),
    ).toEqual([
      { severity: 'bug', count: 1 },
      { severity: 'suggestion', count: 2 },
    ]);
  });
});
