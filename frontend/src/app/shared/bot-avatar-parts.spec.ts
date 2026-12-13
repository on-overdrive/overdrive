import { describe, expect, it } from 'vitest';
import { BOT_EYES, faceOf, generatedFace, inkFor, randomFace } from './bot-avatar-parts';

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
    expect(inkFor('#1e293b')).toBe('#ffffff');
  });
});
