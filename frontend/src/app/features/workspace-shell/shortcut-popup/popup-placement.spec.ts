import { describe, expect, it } from 'vitest';
import { placePopup } from './popup-placement';

const size = { width: 100, height: 30 };
const window = { width: 800, height: 600 };

function buttonAt(left: number, top: number) {
  return { left, right: left + 20, top, bottom: top + 20 };
}

describe('placePopup', () => {
  const cases = [
    { name: 'under the button', at: [400, 10], expected: { left: 360, top: 36 } },
    { name: 'over it at the bottom', at: [400, 575], expected: { left: 360, top: 539 } },
    { name: 'inside the left edge', at: [2, 10], expected: { left: 8, top: 36 } },
    { name: 'inside the right edge', at: [778, 10], expected: { left: 692, top: 36 } },
  ];
  for (const { name, at, expected } of cases) {
    it(`goes ${name}`, () => {
      expect(placePopup(buttonAt(at[0], at[1]), size, window)).toEqual(expected);
    });
  }
});
