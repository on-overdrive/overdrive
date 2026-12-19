import { describe, expect, it } from 'vitest';
import { beforeIdOf, moveNextTo } from './bot-order';

describe('moveNextTo', () => {
  it.each([
    ['before', ['c', 'a', 'b']],
    ['after', ['a', 'c', 'b']],
  ] as const)('puts an item %s another', (place, expected) => {
    expect(moveNextTo(['a', 'b', 'c'], 'c', 'a', place)).toEqual(expected);
  });

  it('puts an item last when its target is unknown', () => {
    expect(moveNextTo(['a', 'b'], 'a', 'z', 'before')).toEqual(['b', 'a']);
  });
});

describe('beforeIdOf', () => {
  const ids = ['a', 'b', 'c'];

  it('names the target to go before it', () => {
    expect(beforeIdOf(ids, 'c', 'a', 'before')).toBe('a');
  });

  it('names the item after the target to go after it', () => {
    expect(beforeIdOf(ids, 'c', 'a', 'after')).toBe('b');
  });

  it('is empty to go last, after the last item or next to nothing', () => {
    expect(beforeIdOf(ids, 'a', 'c', 'after')).toBe('');
    expect(beforeIdOf(ids, 'a', 'z', 'before')).toBe('');
  });

  it('skips the dragged item itself', () => {
    expect(beforeIdOf(ids, 'b', 'a', 'after')).toBe('c');
  });
});
