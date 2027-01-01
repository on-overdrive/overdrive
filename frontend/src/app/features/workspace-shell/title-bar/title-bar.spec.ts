import { describe, expect, it } from 'vitest';
import { maximisesOnDoubleClick } from './title-bar';

describe('maximisesOnDoubleClick', () => {
  const cases = [
    { name: 'a free part of a frameless bar', frameless: true, draggable: ' drag', expected: true },
    { name: 'a button of a frameless bar', frameless: true, draggable: 'no-drag', expected: false },
    { name: 'a bar the system frames', frameless: false, draggable: 'drag', expected: false },
  ];
  for (const testCase of cases) {
    it(`${testCase.expected ? 'maximises' : 'leaves'} the window on ${testCase.name}`, () => {
      expect(maximisesOnDoubleClick(testCase.frameless, testCase.draggable)).toBe(
        testCase.expected,
      );
    });
  }
});
