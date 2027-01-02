import { describe, expect, it } from 'vitest';
import { folded } from './folded';

describe('a searched text', () => {
  it.each([
    ['RÉDUIT à Noël', 'reduit a noel'],
    ['C’est l‘étape\u00a0:\nsuivante', "c'est l'etape : suivante"],
    ['أُعيدت', 'اعيدت'],
    ['100% cart_total "x"', '100% cart_total "x"'],
    ['检查', '检查'],
  ])('has no case nor accents, and plain spaces and quotes: %s', (text, plain) => {
    expect(folded(text)).toBe(plain);
  });
});
