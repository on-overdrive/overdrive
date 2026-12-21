import type { ReviewSide } from '@shared/merge-editor/merge-editor';

/** A comment of the user on lines of a changed file, waiting to be sent. */
export interface ReviewComment {
  identifier: string;
  path: string;
  side: ReviewSide;
  start: number;
  end: number;
  /** The commented lines, as they were when the user commented. */
  excerpt: string;
  text: string;
}

/** Lines of code quoted under a comment, so a long selection stays readable. */
const EXCERPT_MAXIMUM_LINES = 12;

const REVIEW_INTRODUCTION =
  'Here is my review of your changes. Address each comment, then tell me briefly what you changed.';

/** Writes the comments as one message for the agent, in the order of the files. */
export function composeReviewMessage(comments: ReviewComment[]): string {
  const ordered = [...comments].sort(
    (first, second) => first.path.localeCompare(second.path) || first.start - second.start,
  );
  const items = ordered.map((comment, index) =>
    [`${index + 1}. ${location(comment)}`, quote(comment.excerpt), comment.text.trim()]
      .filter(Boolean)
      .join('\n'),
  );
  return [REVIEW_INTRODUCTION, ...items].join('\n\n');
}

/** A comment on line 0 is about the whole file. */
function location(comment: ReviewComment): string {
  const lines =
    comment.start === comment.end ? `${comment.start}` : `${comment.start}-${comment.end}`;
  const where = comment.start > 0 ? `${comment.path}:${lines}` : comment.path;
  return comment.side === 'base' ? `${where} (removed code, as it was before your changes)` : where;
}

function quote(excerpt: string): string {
  if (!excerpt.trim()) {
    return '';
  }
  const lines = excerpt.split('\n');
  const kept = lines.slice(0, EXCERPT_MAXIMUM_LINES);
  if (lines.length > kept.length) {
    kept.push('…');
  }
  return '```\n' + kept.join('\n') + '\n```';
}
