import { describe, expect, it } from 'vitest';
import {
  BOT_EYES,
  BOT_SHAPES,
  faceOf,
  generatedFace,
  inkFor,
  isCreature,
  randomFace,
} from './bot-avatar-parts';

describe('bot faces', () => {
  it('gives a name the same face every time, the case aside', () => {
    expect(generatedFace('Atlas')).toEqual(generatedFace(' atlas '));
    const faces = new Set(
      ['Atlas', 'Pixel', 'Nova', 'Echo', 'Rex'].map((name) => JSON.stringify(generatedFace(name))),
    );
    expect(faces.size).toBeGreaterThan(1);
  });

  it('keeps the saved parts and fills the unknown ones from the name', () => {
    const generated = generatedFace('Atlas');
    const face = faceOf(
      { shape: 'drop', eyes: 'lasers', mouth: '', accessory: 'leaf', color: '#123abc' },
      'Atlas',
    );
    expect(face).toEqual({ ...generated, shape: 'drop', accessory: 'leaf', color: '#123abc' });
    expect(faceOf(undefined, 'Atlas')).toEqual(generated);
  });

  it('moves as before until a motion is chosen, and keeps the chosen one', () => {
    expect(faceOf({ motion: '' }, 'Atlas').motion).toBe('look');
    expect(faceOf({ motion: 'moonwalk' }, 'Atlas').motion).toBe('look');
    expect(faceOf({ motion: 'none' }, 'Atlas').motion).toBe('none');
  });

  it('turns the glasses that were eyes into glasses on eyes', () => {
    const face = faceOf({ eyes: 'glasses' }, 'Atlas');
    expect([face.eyes, face.eyewear]).toEqual(['dots', 'round']);
    expect(faceOf({ eyes: 'glasses', eyewear: 'none' }, 'Atlas').eyewear).toBe('none');
  });

  it('leaves the later shapes, eyes and colors out of the face a name gives', () => {
    const faces = Array.from({ length: 200 }, (_, index) => generatedFace(`bot ${index}`));
    expect(faces.some((face) => isCreature(face.shape))).toBe(false);
    expect(faces.some((face) => ['bars', 'specks'].includes(face.eyes))).toBe(false);
    expect(faces.some((face) => ['#6f7077', '#e8b04f', '#e65fae'].includes(face.color))).toBe(
      false,
    );
  });

  it('keeps a chosen creature with plain eyes', () => {
    const face = faceOf({ shape: 'cat', eyes: 'bars', mouth: 'none' }, 'Atlas');
    expect([face.shape, face.eyes, face.mouth]).toEqual(['cat', 'bars', 'none']);
    expect(randomFace(() => 0.999).shape).toBe(BOT_SHAPES[BOT_SHAPES.length - 1]);
  });

  it('draws every part among its choices', () => {
    const face = randomFace(() => 0.999);
    expect(face.eyes).toBe(BOT_EYES[BOT_EYES.length - 1]);
    // A bot drawn by chance moves: staying still is for the user to choose.
    expect(face.motion).toBe('dance');
  });

  it('gives a bot made before temperaments the one of its name, and keeps the chosen one', () => {
    expect(faceOf({ temperament: '' }, 'Atlas').temperament).toBe(
      generatedFace('Atlas').temperament,
    );
    expect(faceOf({ temperament: 'grumpy' }, 'Atlas').temperament).toBe('grumpy');
  });
});

describe('inkFor', () => {
  it('gives dark eyes to the soft colors and white ones to dark bodies', () => {
    expect(inkFor('#ffd966')).toBe('#2b2d42');
    expect(inkFor('#7cc6fe')).toBe('#2b2d42');
    expect(inkFor('#6f7077')).toBe('#2b2d42');
    expect(inkFor('#1e293b')).toBe('#ffffff');
  });
});
