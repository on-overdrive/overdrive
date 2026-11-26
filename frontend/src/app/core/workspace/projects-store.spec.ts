import { describe, expect, it } from 'vitest';
import { moveIdentifier } from './projects-store';

describe('moveIdentifier', () => {
  it('places a project before or after another', () => {
    expect(moveIdentifier(['a', 'b', 'c'], 'c', 'a', false)).toEqual(['c', 'a', 'b']);
    expect(moveIdentifier(['a', 'b', 'c'], 'a', 'b', true)).toEqual(['b', 'a', 'c']);
    expect(moveIdentifier(['a', 'b'], 'a', 'a', true)).toEqual(['a', 'b']);
  });
});
