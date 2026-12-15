import { describe, expect, it } from 'vitest';
import { placeCard, visibleArea } from './tour-placement';

const VIEWPORT = { width: 1000, height: 700 };
const CARD = { width: 360, height: 200 };

describe('placeCard', () => {
  const cases = [
    {
      name: 'under the element',
      anchor: { top: 10, left: 100, width: 26, height: 26 },
      expected: { top: 50, left: 100 },
    },
    {
      name: 'over an element at the bottom',
      anchor: { top: 650, left: 100, width: 26, height: 26 },
      expected: { top: 436, left: 100 },
    },
    {
      name: 'inside the window for an element at its end',
      anchor: { top: 10, left: 960, width: 26, height: 26 },
      expected: { top: 50, left: 628 },
    },
    {
      name: 'in the corner of a whole screen',
      anchor: { top: 50, left: 260, width: 740, height: 620 },
      expected: { top: 442, left: 612 },
    },
    {
      name: 'in the center without an element',
      anchor: undefined,
      expected: { top: 250, left: 320 },
    },
  ];
  for (const testCase of cases) {
    it(`puts the card ${testCase.name}`, () => {
      expect(placeCard(testCase.anchor, CARD, VIEWPORT)).toEqual(testCase.expected);
    });
  }
});

describe('visibleArea', () => {
  const at = (top: number, size: number) =>
    ({ getBoundingClientRect: () => new DOMRect(5, top, size, size) }) as unknown as Element;

  it('takes the first element on screen', () => {
    expect(visibleArea([at(0, 0), at(900, 20), at(40, 20)], VIEWPORT)?.top).toBe(40);
  });

  it('finds none when every element is hidden', () => {
    expect(visibleArea([at(0, 0)], VIEWPORT)).toBeUndefined();
  });
});
