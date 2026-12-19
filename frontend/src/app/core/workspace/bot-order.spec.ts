import { describe, expect, it } from 'vitest';
import { arrangeBots, dropBot, moveNextTo, togglePin } from './bot-order';

const bots = ['a', 'b', 'c', 'd'].map((id) => ({ id }));
const ids = (items: { id: string }[]) => items.map((item) => item.id);

describe('moveNextTo', () => {
  it.each([
    ['before', ['c', 'a', 'b']],
    ['after', ['a', 'c', 'b']],
  ] as const)('puts a bot %s another', (place, expected) => {
    expect(moveNextTo(['a', 'b', 'c'], 'c', 'a', place)).toEqual(expected);
  });

  it('puts a bot last when its target is unknown', () => {
    expect(moveNextTo(['a', 'b'], 'a', 'z', 'before')).toEqual(['b', 'a']);
  });
});

describe('arrangeBots', () => {
  it('puts the pinned bots apart and the new ones last', () => {
    const arranged = arrangeBots(bots, { order: ['c', 'a'], pinned: ['d'] });
    expect(ids(arranged.pinned)).toEqual(['d']);
    expect(ids(arranged.others)).toEqual(['c', 'a', 'b']);
  });
});

describe('dropBot', () => {
  const ordering = { order: ['a', 'b'], pinned: ['c', 'd'] };

  it('pins a bot dropped next to a pinned one', () => {
    expect(dropBot(ordering, 'a', 'd', 'before')).toEqual({
      order: ['b'],
      pinned: ['c', 'a', 'd'],
    });
  });

  it('unpins a bot dropped next to another one', () => {
    expect(dropBot(ordering, 'c', 'b', 'after')).toEqual({
      order: ['a', 'b', 'c'],
      pinned: ['d'],
    });
  });

  it('leaves a bot dropped on itself', () => {
    expect(dropBot(ordering, 'a', 'a', 'after')).toBe(ordering);
  });
});

describe('togglePin', () => {
  it('pins last and unpins first', () => {
    const pinned = togglePin({ order: ['a', 'b'], pinned: ['c'] }, 'a');
    expect(pinned).toEqual({ order: ['b'], pinned: ['c', 'a'] });
    expect(togglePin(pinned, 'c')).toEqual({ order: ['c', 'b'], pinned: ['a'] });
  });
});
