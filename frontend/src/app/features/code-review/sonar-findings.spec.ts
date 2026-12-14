import { describe, expect, it } from 'vitest';
import type { SonarIssue } from '@backend/features/reviews';
import { composeSonarMessage, sonarFindings } from './sonar-findings';

const issue = (overrides: Partial<SonarIssue>): SonarIssue => ({
  key: 'A1',
  path: 'src/a.go',
  line: 3,
  type: 'CODE_SMELL',
  severity: 'MAJOR',
  message: 'Define a constant',
  rule: 'go:S1192',
  url: '',
  ...overrides,
});

describe('sonarFindings', () => {
  it('shows bugs as bugs, vulnerabilities as risks and code smells as suggestions', () => {
    const findings = sonarFindings([
      issue({ type: 'BUG', severity: 'CRITICAL' }),
      issue({ type: 'VULNERABILITY' }),
      issue({ type: 'SECURITY_HOTSPOT' }),
      issue({ type: 'CODE_SMELL' }),
    ]);

    expect(findings.map((finding) => finding.severity)).toEqual([
      'bug',
      'risk',
      'risk',
      'suggestion',
    ]);
    expect(findings[0]).toEqual({
      path: 'src/a.go',
      line: 3,
      severity: 'bug',
      title: 'Define a constant',
      detail: 'Critical · go:S1192',
    });
  });

  it('leaves out the issues on the whole project, which have no line to show', () => {
    expect(sonarFindings([issue({ path: '' }), issue({})])).toHaveLength(1);
  });
});

describe('composeSonarMessage', () => {
  it('lists the issues by file and line, with a link to all of them', () => {
    const message = composeSonarMessage(
      [
        issue({
          path: 'src/b.go',
          line: 8,
          message: 'Remove this password',
          type: 'VULNERABILITY',
        }),
        issue({ line: 0, message: 'Split this file' }),
        issue({ path: '', line: 0, message: 'Add a licence' }),
      ],
      'https://sonarcloud.io/project/issues?id=acme',
    );

    expect(message).toBe(
      [
        'Sonar found these issues on your changes. Fix each one, or tell me why it should stay, then commit and push.',
        '1. The whole project [CODE_SMELL MAJOR, go:S1192]\nAdd a licence',
        '2. src/a.go [CODE_SMELL MAJOR, go:S1192]\nSplit this file',
        '3. src/b.go:8 [VULNERABILITY MAJOR, go:S1192]\nRemove this password',
        'All the issues: https://sonarcloud.io/project/issues?id=acme',
      ].join('\n\n'),
    );
  });

  it('keeps a long list short and says how many issues are left', () => {
    const issues = Array.from({ length: 105 }, (_, index) => issue({ line: index + 1 }));

    const message = composeSonarMessage(issues, '');

    expect(message).toContain('100. src/a.go:100 ');
    expect(message).not.toContain('101. ');
    expect(message.endsWith('And 5 more: fix these first.')).toBe(true);
  });
});
