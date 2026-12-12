import type { BoardPullRequest } from '@backend/features/reviews';

/** The first instruction of an agent that starts the review without waiting. */
export const REVIEW_PROMPT =
  'Review the pull request described in the context of this task, following its instructions, and report your findings.';

/**
 * The brief of a review, its placeholders filled with the pull request.
 * The user can write another one in the settings.
 */
export const DEFAULT_REVIEW_BRIEF = `# Review of pull request #{number}: {title}

{url}

{facts}

## How to review

1. Read the description and the discussion: {discussion}.
2. Read the changes with \`git fetch origin {baseBranch}\` then \`git diff origin/{baseBranch}...HEAD\`, and open the files around them when the diff is not enough.
3. Check that the change does what the description says, and look for bugs, regressions, security issues, missing tests and unclear code.
4. List your findings, the most serious first, each with its file and line, why it matters and a suggested fix. Say plainly when you find nothing serious.

Do not change the code, commit or comment on the pull request unless the user asks.`;

/** The placeholders a brief can hold. */
export const REVIEW_PLACEHOLDERS = [
  'number',
  'title',
  'url',
  'author',
  'branch',
  'baseBranch',
  'facts',
  'discussion',
] as const;

type ReviewPlaceholder = (typeof REVIEW_PLACEHOLDERS)[number];

const PLACEHOLDER_PATTERN = /\{(\w+)\}/g;
const GITHUB = 'github';
const GITHUB_HOST = 'github.com';
const GITLAB = 'gitlab';

/**
 * The brief of an agent reviewing a pull request, written in the context of
 * its task: the template with its placeholders filled. An unknown
 * placeholder is left as it is.
 */
export function reviewInstructions(
  pullRequest: BoardPullRequest,
  template: string = DEFAULT_REVIEW_BRIEF,
): string {
  const values: Record<ReviewPlaceholder, string> = {
    number: String(pullRequest.number),
    title: pullRequest.title,
    url: pullRequest.url,
    author: pullRequest.author,
    branch: pullRequest.branch,
    baseBranch: pullRequest.baseBranch,
    facts: factsOf(pullRequest),
    discussion: discussionCommand(pullRequest),
  };
  return (template.trim() || DEFAULT_REVIEW_BRIEF).replace(PLACEHOLDER_PATTERN, (match, name) =>
    name in values ? values[name as ReviewPlaceholder] : match,
  );
}

/** What the agent should know of the pull request before reading it. */
function factsOf(pullRequest: BoardPullRequest): string {
  const failing = pullRequest.failingChecks ?? [];
  return [
    `- Author: ${pullRequest.author}`,
    `- Branch: ${pullRequest.branch} into ${pullRequest.baseBranch}`,
    `- Size: ${pullRequest.changedFiles} files, +${pullRequest.additions} −${pullRequest.deletions}`,
    pullRequest.checksSummary ? `- Checks: ${pullRequest.checksSummary}` : '',
    failing.length > 0 ? `- Failing checks: ${failing.join(', ')}` : '',
    pullRequest.hasConflicts ? `- It conflicts with ${pullRequest.baseBranch}.` : '',
    pullRequest.draft ? '- It is a draft.' : '',
    pullRequest.comments > 0 ? `- Comments so far: ${pullRequest.comments}` : '',
  ]
    .filter((fact) => fact !== '')
    .join('\n');
}

/** How the agent reads the description and comments of the pull request. */
function discussionCommand(pullRequest: BoardPullRequest): string {
  const repository = pullRequest.repository;
  if (repository.provider === GITLAB && repository.url) {
    return `\`glab mr view ${pullRequest.number} --repo ${repository.url} --comments\`, or ${pullRequest.url}`;
  }
  if (repository.provider !== GITHUB || !repository.owner || !repository.name) {
    return `open ${pullRequest.url}`;
  }
  const host = repository.host && repository.host !== GITHUB_HOST ? `${repository.host}/` : '';
  return `\`gh pr view ${pullRequest.number} --repo ${host}${repository.owner}/${repository.name} --comments\`, or ${pullRequest.url}`;
}
