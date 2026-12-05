import type { BoardPullRequest } from '@backend/features/reviews';

/** The first instruction of an agent that starts the review without waiting. */
export const REVIEW_PROMPT =
  'Review the pull request described in the context of this task, following its instructions, and report your findings.';

const GITHUB = 'github';
const GITHUB_HOST = 'github.com';

/** The brief of an agent reviewing a pull request, written in the context of its task. */
export function reviewInstructions(pullRequest: BoardPullRequest): string {
  const failing = pullRequest.failingChecks ?? [];
  const facts = [
    `- Author: ${pullRequest.author}`,
    `- Branch: ${pullRequest.branch} into ${pullRequest.baseBranch}`,
    `- Size: ${pullRequest.changedFiles} files, +${pullRequest.additions} −${pullRequest.deletions}`,
    pullRequest.checksSummary ? `- Checks: ${pullRequest.checksSummary}` : '',
    failing.length > 0 ? `- Failing checks: ${failing.join(', ')}` : '',
    pullRequest.hasConflicts ? `- It conflicts with ${pullRequest.baseBranch}.` : '',
    pullRequest.draft ? '- It is a draft.' : '',
    pullRequest.comments > 0 ? `- Comments so far: ${pullRequest.comments}` : '',
  ].filter((fact) => fact !== '');
  return [
    `# Review of pull request #${pullRequest.number}: ${pullRequest.title}`,
    pullRequest.url,
    facts.join('\n'),
    '## How to review',
    [
      `1. Read the description and the discussion: ${discussionCommand(pullRequest)}.`,
      `2. Read the changes with \`git fetch origin ${pullRequest.baseBranch}\` then \`git diff origin/${pullRequest.baseBranch}...HEAD\`, and open the files around them when the diff is not enough.`,
      '3. Check that the change does what the description says, and look for bugs, regressions, security issues, missing tests and unclear code.',
      '4. List your findings, the most serious first, each with its file and line, why it matters and a suggested fix. Say plainly when you find nothing serious.',
    ].join('\n'),
    'Do not change the code, commit or comment on the pull request unless the user asks.',
  ].join('\n\n');
}

/** How the agent reads the description and comments of the pull request. */
function discussionCommand(pullRequest: BoardPullRequest): string {
  const repository = pullRequest.repository;
  if (repository.provider !== GITHUB || !repository.owner || !repository.name) {
    return `open ${pullRequest.url}`;
  }
  const host = repository.host && repository.host !== GITHUB_HOST ? `${repository.host}/` : '';
  return `\`gh pr view ${pullRequest.number} --repo ${host}${repository.owner}/${repository.name} --comments\`, or ${pullRequest.url}`;
}
