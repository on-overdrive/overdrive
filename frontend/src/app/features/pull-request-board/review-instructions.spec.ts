import { describe, expect, it } from 'vitest';
import type { BoardPullRequest } from '@backend/features/reviews';
import { reviewInstructions } from './review-instructions';

function pullRequest(change: Partial<BoardPullRequest> = {}): BoardPullRequest {
  return {
    repository: { provider: 'github', host: 'github.com', owner: 'acme', name: 'api', url: '' },
    projectId: 'project',
    number: 42,
    title: 'Fix the login',
    url: 'https://github.com/acme/api/pull/42',
    author: 'dana',
    branch: 'fix/login',
    baseBranch: 'main',
    draft: false,
    hasConflicts: false,
    comments: 0,
    additions: 10,
    deletions: 2,
    changedFiles: 3,
    checksSummary: '',
    failingChecks: null,
    ...change,
  } as BoardPullRequest;
}

describe('reviewInstructions', () => {
  it('describes the pull request and how to read it', () => {
    const brief = reviewInstructions(pullRequest());
    expect(brief).toContain('# Review of pull request #42: Fix the login');
    expect(brief).toContain('- Branch: fix/login into main');
    expect(brief).toContain('gh pr view 42 --repo acme/api --comments');
    expect(brief).toContain('git diff origin/main...HEAD');
    expect(brief).not.toContain('Failing checks');
  });

  it('names the host of GitHub Enterprise', () => {
    const brief = reviewInstructions(
      pullRequest({
        repository: {
          provider: 'github',
          host: 'git.acme.io',
          owner: 'acme',
          name: 'api',
          url: '',
        },
      }),
    );
    expect(brief).toContain('--repo git.acme.io/acme/api');
  });

  it('sends the agent to the page of a Gitea pull request', () => {
    const brief = reviewInstructions(
      pullRequest({
        repository: {
          provider: 'gitea',
          host: 'gitea.acme.io',
          owner: 'acme',
          name: 'api',
          url: '',
        },
        url: 'https://gitea.acme.io/acme/api/pulls/42',
      }),
    );
    expect(brief).toContain('open https://gitea.acme.io/acme/api/pulls/42');
  });

  it('reads a GitLab merge request with its command line tool', () => {
    const brief = reviewInstructions(
      pullRequest({
        repository: {
          provider: 'gitlab',
          host: 'gitlab.acme.io',
          owner: 'acme/team',
          name: 'api',
          url: 'https://gitlab.acme.io/acme/team/api',
        },
        url: 'https://gitlab.acme.io/acme/team/api/-/merge_requests/42',
      }),
    );
    expect(brief).toContain(
      'glab mr view 42 --repo https://gitlab.acme.io/acme/team/api --comments',
    );
  });

  it('warns about failing checks, conflicts and drafts', () => {
    const brief = reviewInstructions(
      pullRequest({ failingChecks: ['lint', 'test'], hasConflicts: true, draft: true }),
    );
    expect(brief).toContain('- Failing checks: lint, test');
    expect(brief).toContain('- It conflicts with main.');
    expect(brief).toContain('- It is a draft.');
  });

  it('fills the placeholders of a brief the user wrote', () => {
    const brief = reviewInstructions(
      pullRequest(),
      'Look at #{number} ({branch} → {baseBranch}) by {author}, keep {unknown}.',
    );
    expect(brief).toBe('Look at #42 (fix/login → main) by dana, keep {unknown}.');
  });

  it('falls back on the default brief when the one of the user is blank', () => {
    expect(reviewInstructions(pullRequest(), '  \n')).toBe(reviewInstructions(pullRequest()));
  });
});
