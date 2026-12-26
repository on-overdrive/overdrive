import { describe, expect, it } from 'vitest';
import { BOT_TEMPERAMENTS } from './bot-avatar-parts';
import { expressionOf, eyesOf, frameRadiusOf, lidOf, plainEyeOf } from './bot-expression';

describe('expressionOf', () => {
  it('gives every temperament a face of its own', () => {
    const faces = BOT_TEMPERAMENTS.map(({ value }) => JSON.stringify(expressionOf(value, 'idle')));
    expect(new Set(faces).size).toBe(BOT_TEMPERAMENTS.length);
  });

  it('looks at the user while it waits, still in character', () => {
    const waiting = expressionOf('grumpy', 'waiting');
    const idle = expressionOf('grumpy', 'idle');
    expect([waiting.left.gazeX, waiting.left.gazeY]).toEqual([0, 0]);
    expect(waiting.left.upperLid).toBeLessThan(idle.left.upperLid!);
    expect(waiting.left.slant).toBe(idle.left.slant);
  });
});

describe('plain eyes', () => {
  it('move apart for glasses, whose lenses do not cross', () => {
    const [left, right] = eyesOf('bars', false, true);
    expect(right.x - left.x).toBeGreaterThan(frameRadiusOf(left) + frameRadiusOf(right));
    const [closeLeft, closeRight] = eyesOf('bars');
    expect(closeRight.x - closeLeft.x).toBeLessThan(right.x - left.x);
  });

  it('show every temperament', () => {
    const drawn = BOT_TEMPERAMENTS.map(({ value }) => {
      const { left, right } = expressionOf(value, 'idle');
      const eyes = eyesOf('bars');
      return JSON.stringify([
        plainEyeOf(eyes[0], left, left.slant, false),
        plainEyeOf(eyes[1], right, -right.slant, false),
      ]);
    });
    expect(new Set(drawn).size).toBe(BOT_TEMPERAMENTS.length);
  });
});

describe('lidOf', () => {
  const eye = { x: 20, y: 30, radiusX: 9.5, radiusY: 9.5 };

  it('covers the half of the eye above its middle', () => {
    expect(lidOf(eye, 0, 0, 'upper')).toEqual({
      cover: 'M10 30 A10 10 0 0 1 30 30 Z',
      line: 'M10 30 L30 30',
    });
  });

  it('takes the long way round to cover more than half', () => {
    expect(lidOf(eye, 0.5, 0, 'upper')!.cover).toContain('0 1 1');
    expect(lidOf(eye, 0.5, 0, 'lower')!.cover).toContain('0 0 0');
  });

  it('covers nothing when it misses the eye', () => {
    expect(lidOf(eye, -1.2, 0, 'upper')).toBeUndefined();
  });
});
