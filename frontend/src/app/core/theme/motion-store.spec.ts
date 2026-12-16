import { describe, expect, it } from 'vitest';
import { motionOf } from './motion-store';

describe('motionOf', () => {
  it('follows the system unless the user chose', () => {
    expect(motionOf('system', false)).toBe('full');
    expect(motionOf('system', true)).toBe('reduced');
    expect(motionOf('on', true)).toBe('full');
    expect(motionOf('off', false)).toBe('reduced');
  });
});
