import { describe, expect, it } from 'vitest';
import type { BoardPullRequest } from '@backend/features/reviews';
import { attentionCount, boardColumns } from './board-columns';

const pullRequest = (number: number, fields: Partial<BoardPullRequest>) =>
  ({
    number,
    draft: false,
    hasConflicts: false,
    checks: 'none',
    decision: 'waiting',
    myReview: 'none',
    myReviewOutdated: false,
    ...fields,
  }) as BoardPullRequest;

const numbersOf = (side: 'authored' | 'toReview', pullRequests: BoardPullRequest[]) =>
  Object.fromEntries(
    boardColumns(side, pullRequests).map((column) => [
      column.identifier,
      column.pullRequests.map((each) => each.number),
    ]),
  );

describe('boardColumns', () => {
  it('sorts the pull requests the user wrote', () => {
    expect(
      numbersOf('authored', [
        pullRequest(1, { decision: 'changesRequested' }),
        pullRequest(2, { decision: 'approved', hasConflicts: true }),
        pullRequest(3, { decision: 'approved' }),
        pullRequest(4, { decision: 'commented' }),
        pullRequest(5, { draft: true, decision: 'changesRequested' }),
      ]),
    ).toEqual({ actionNeeded: [1, 2], waiting: [4], approved: [3], draft: [5] });
  });

  it('sorts the pull requests the user reviews', () => {
    expect(
      numbersOf('toReview', [
        pullRequest(1, {}),
        pullRequest(2, { myReview: 'approved', myReviewOutdated: true }),
        pullRequest(3, { myReview: 'changesRequested' }),
        pullRequest(4, { myReview: 'approved' }),
      ]),
    ).toEqual({ toReview: [1], updated: [2], reviewed: [3], approvedByMe: [4] });
  });

  it('counts what waits for the user', () => {
    const pullRequests = [
      pullRequest(1, {}),
      pullRequest(2, { myReview: 'commented', myReviewOutdated: true }),
      pullRequest(3, { myReview: 'approved' }),
    ];
    expect(attentionCount('toReview', pullRequests)).toBe(2);
  });
});
