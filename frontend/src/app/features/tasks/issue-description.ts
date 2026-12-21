import type { TrackerIssue } from '@core/integrations/issue-trackers-store';

/** The tracker issue a new task is about, as the dialog holds it. */
export interface TaskIssue {
  key: string;
  link: string;
  /** The issue read from its tracker, when one is connected. */
  issue: TrackerIssue | undefined;
  trackerConnected: boolean;
}

/**
 * What the agent learns of the tracker issue the task is about, and what it
 * says; without a connected tracker, at least its key and link. Empty without
 * an issue.
 */
export function issueDescription({ key, link, issue, trackerConnected }: TaskIssue): string {
  if (!key) {
    return '';
  }
  const brief = issue?.brief;
  if (brief) {
    return brief;
  }
  // A brief still on its way is read by the backend, from the key in the
  // title, while it prepares the worktree.
  if (trackerConnected) {
    return '';
  }
  return `Issue ${key}${link ? ': ' + link : ''}`;
}
