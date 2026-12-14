import type { LineMatch } from '@backend/features/files/models';

/** A line cut around its first match, to show the match highlighted. */
export function splitAtMatch(line: LineMatch): { before: string; match: string; after: string } {
  return {
    before: line.text.slice(0, line.start),
    match: line.text.slice(line.start, line.end),
    after: line.text.slice(line.end),
  };
}
