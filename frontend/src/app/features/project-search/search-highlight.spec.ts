import { describe, expect, it } from 'vitest';
import { splitAtMatch } from './search-highlight';

describe('splitAtMatch', () => {
  it('cuts the line around the match', () => {
    const parts = splitAtMatch({ number: 1, text: 'say Hello there', start: 4, end: 9 });

    expect(parts).toEqual({ before: 'say ', match: 'Hello', after: ' there' });
  });

  it('leaves the text before empty for a match at the start', () => {
    const parts = splitAtMatch({ number: 1, text: 'Hello there', start: 0, end: 5 });

    expect(parts.before).toBe('');
    expect(parts.match).toBe('Hello');
  });
});
