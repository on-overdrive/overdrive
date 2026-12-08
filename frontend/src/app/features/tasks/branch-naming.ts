/** Longest slug, as the worktree manager cuts it. */
const MAXIMUM_SLUG_LENGTH = 48;

/** A Jira or Linear issue key such as ABC-123. */
const ISSUE_KEY = '[A-Z][A-Z0-9_]+-\\d+';
const ISSUE_LINK = new RegExp(
  `https?://\\S*?(?:/browse/|/issue/|[?&]selectedIssue=)(${ISSUE_KEY})[^\\s]*`,
);
const ISSUE_KEY_AT_START = new RegExp(`^\\s*\\[?(${ISSUE_KEY})\\]?[\\s:–-]*`);

/** A tracker issue named in a task title. */
export interface IssueReference {
  key: string;
  /** The rest of the title, without the key. */
  summary: string;
}

/**
 * Turns a title into a branch-safe name: lower case ASCII letters, digits and
 * dashes, like the worktree manager does.
 */
export function slugify(text: string): string {
  const slug = text
    .normalize('NFD')
    .replace(/\p{Mn}/gu, '')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+|-+$/g, '');
  return slug.slice(0, MAXIMUM_SLUG_LENGTH).replace(/-+$/, '');
}

/**
 * Replaces a pasted Jira or Linear link by its issue key, so the title reads
 * "ABC-123 …". It returns the link found, if any.
 */
export function replaceIssueLink(title: string): { title: string; link?: string } {
  const match = ISSUE_LINK.exec(title);
  if (!match) {
    return { title };
  }
  const replaced = (
    title.slice(0, match.index) +
    match[1] +
    ' ' +
    title.slice(match.index + match[0].length)
  )
    .replace(/\s+/g, ' ')
    .trimStart();
  return { title: replaced, link: match[0] };
}

const ISSUE_KEY_ALONE = new RegExp(`^\\s*\\[?(${ISSUE_KEY})\\]?\\s*$`, 'i');

/**
 * The issue an issue field holds: a key, in any case, or a link to the issue.
 * It returns nothing for any other text, such as a key still being typed.
 */
export function issueKeyIn(text: string): { key: string; link?: string } | undefined {
  const link = ISSUE_LINK.exec(text);
  if (link) {
    return { key: link[1], link: link[0] };
  }
  const alone = ISSUE_KEY_ALONE.exec(text.toUpperCase());
  return alone ? { key: alone[1] } : undefined;
}

/** The tracker issue a title starts with, such as "ABC-123 Fix the login". */
export function issueReferenceOf(title: string): IssueReference | undefined {
  const match = ISSUE_KEY_AT_START.exec(title);
  return match ? { key: match[1], summary: title.slice(match[0].length) } : undefined;
}

/** An issue key inside a branch name, such as feature/WEB-42-fix-login. */
const ISSUE_KEY_IN_BRANCH = new RegExp(`(?:^|[/_-])(${ISSUE_KEY})(?=$|[/_-])`);

/** The tracker issue a task is about: the key its title starts with, or one in its branch. */
export function issueKeyOf(title: string, branch: string): string | undefined {
  return issueReferenceOf(title)?.key ?? ISSUE_KEY_IN_BRANCH.exec(branch)?.[1];
}

/**
 * The branch of a new task: the prefix, then the issue key when the title
 * starts with one, then the slug of the title.
 */
export function branchNameFor(title: string, prefix: string): string {
  const issue = issueReferenceOf(title);
  const slug = slugify(issue ? issue.summary : title);
  const name = issue ? [issue.key, slug].filter(Boolean).join('-') : slug;
  return name ? prefix + name : '';
}

/** The prefix of a branch name, such as "feature/", or nothing. */
export function branchPrefixOf(branchName: string): string {
  const slash = branchName.lastIndexOf('/');
  return slash < 0 ? '' : branchName.slice(0, slash + 1);
}
