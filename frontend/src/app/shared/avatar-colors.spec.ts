import { describe, expect, it } from 'vitest';
import {
  AVATAR_PALETTE,
  defaultAvatarColor,
  defaultAvatarLetter,
  readableTextColor,
} from './avatar-colors';

describe('avatar colors', () => {
  it('gives a stable palette color to a name', () => {
    expect(defaultAvatarColor('overdrive')).toBe(defaultAvatarColor('overdrive'));
    expect(AVATAR_PALETTE).toContain(defaultAvatarColor('awake'));
  });

  it('takes the first letter or digit of a name', () => {
    expect(defaultAvatarLetter('overdrive')).toBe('O');
    expect(defaultAvatarLetter('.dotfiles')).toBe('D');
    expect(defaultAvatarLetter('2048')).toBe('2');
    expect(defaultAvatarLetter('---')).toBe('?');
  });

  it('writes dark letters on light colors', () => {
    expect(readableTextColor('#ffe066')).toBe('#111418');
    expect(readableTextColor('#3e63dd')).toBe('#ffffff');
  });
});
