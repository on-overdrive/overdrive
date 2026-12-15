import type { LineMatch } from '@backend/features/files/models';

/** A line cut around its first match; the offsets count code points, not UTF-16 units. */
export function splitAtMatch(line: LineMatch): { before: string; match: string; after: string } {
  const characters = Array.from(line.text);
  return {
    before: characters.slice(0, line.start).join(''),
    match: characters.slice(line.start, line.end).join(''),
    after: characters.slice(line.end).join(''),
  };
}
