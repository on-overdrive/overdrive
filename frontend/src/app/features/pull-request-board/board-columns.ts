import type { BoardPullRequest } from '@backend/features/reviews';
import type { IconName } from '@shared/icon/icon';

/** The two halves of the board. */
export type BoardSide = 'authored' | 'toReview';

/** A column of the board and the pull requests it holds. */
export interface BoardColumn {
  identifier: string;
  title: string;
  hint: string;
  icon: IconName;
  /** A colour variable of the theme. */
  color: string;
  pullRequests: BoardPullRequest[];
}

type ColumnDefinition = Omit<BoardColumn, 'pullRequests'> & {
  holds: (pullRequest: BoardPullRequest) => boolean;
};

/** Whether the author has something to do: changes asked, conflicts or failing checks. */
export function needsAuthor(pullRequest: BoardPullRequest): boolean {
  return (
    pullRequest.decision === 'changesRequested' ||
    pullRequest.hasConflicts ||
    pullRequest.checks === 'failing'
  );
}

/** Columns of the pull requests the user wrote, the most urgent first. */
const AUTHORED_COLUMNS: ColumnDefinition[] = [
  {
    identifier: 'actionNeeded',
    title: 'To rework',
    hint: 'Changes requested, conflicts or failing checks',
    icon: 'warning',
    color: 'var(--color-danger)',
    holds: (pullRequest) => !pullRequest.draft && needsAuthor(pullRequest),
  },
  {
    identifier: 'waiting',
    title: 'Waiting for review',
    hint: 'No approval yet',
    icon: 'pending',
    color: 'var(--color-info)',
    holds: (pullRequest) =>
      !pullRequest.draft && !needsAuthor(pullRequest) && pullRequest.decision !== 'approved',
  },
  {
    identifier: 'approved',
    title: 'Approved',
    hint: 'Ready to merge',
    icon: 'passed',
    color: 'var(--color-success)',
    holds: (pullRequest) =>
      !pullRequest.draft && !needsAuthor(pullRequest) && pullRequest.decision === 'approved',
  },
  {
    identifier: 'draft',
    title: 'Drafts',
    hint: 'Not ready for review',
    icon: 'edit',
    color: 'var(--color-text-subtle)',
    holds: (pullRequest) => pullRequest.draft,
  },
];

/** Columns of the pull requests the user reviews, from what to do first. */
const TO_REVIEW_COLUMNS: ColumnDefinition[] = [
  {
    identifier: 'toReview',
    title: 'To review',
    hint: 'You have not reviewed them yet',
    icon: 'show',
    color: 'var(--color-warning)',
    holds: (pullRequest) => pullRequest.myReview === 'none',
  },
  {
    identifier: 'updated',
    title: 'Updated since your review',
    hint: 'New commits came after your review',
    icon: 'refresh',
    color: 'var(--color-info)',
    holds: (pullRequest) => pullRequest.myReview !== 'none' && pullRequest.myReviewOutdated,
  },
  {
    identifier: 'reviewed',
    title: 'Waiting for the author',
    hint: 'You asked for changes or commented',
    icon: 'pending',
    color: 'var(--color-text-muted)',
    holds: (pullRequest) =>
      (pullRequest.myReview === 'changesRequested' || pullRequest.myReview === 'commented') &&
      !pullRequest.myReviewOutdated,
  },
  {
    identifier: 'approvedByMe',
    title: 'Approved by you',
    hint: 'Waiting to be merged',
    icon: 'passed',
    color: 'var(--color-success)',
    holds: (pullRequest) => pullRequest.myReview === 'approved' && !pullRequest.myReviewOutdated,
  },
];

/** Sorts pull requests into the columns of one side of the board. */
export function boardColumns(side: BoardSide, pullRequests: BoardPullRequest[]): BoardColumn[] {
  const definitions = side === 'authored' ? AUTHORED_COLUMNS : TO_REVIEW_COLUMNS;
  return definitions.map(({ holds, ...column }) => ({
    ...column,
    pullRequests: pullRequests.filter(holds),
  }));
}

/** How many pull requests of a side wait for the user. */
export function attentionCount(side: BoardSide, pullRequests: BoardPullRequest[]): number {
  const [first, second] = boardColumns(side, pullRequests);
  return side === 'authored'
    ? first.pullRequests.length
    : first.pullRequests.length + second.pullRequests.length;
}
