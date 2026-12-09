import { describe, expect, it } from 'vitest';
import { extractPastedImages } from './pasted-images';

const NAME = 'image-f5e57e1583a81aef.png';

describe('extractPastedImages', () => {
  it.each([
    [
      'a Windows path',
      `use this author C:\\Users\\ada\\AppData\\Local\\Temp\\overdrive\\pasted-images\\${NAME}`,
      'use this author',
    ],
    [
      'a quoted Windows path with a space',
      `see "C:\\Users\\Ada Lovelace\\AppData\\Local\\Temp\\overdrive\\pasted-images\\${NAME}" here`,
      'see  here',
    ],
    [
      'an escaped path with a space',
      `/var/my\\ temp/overdrive/pasted-images/${NAME}\nlook`,
      'look',
    ],
  ])('takes out %s', (_, text, remaining) => {
    expect(extractPastedImages(text)).toEqual({ text: remaining, names: [NAME] });
  });

  it('keeps each image once, in the order of the message', () => {
    const second = 'image-0123456789abcdef.jpg';
    const text = `/tmp/overdrive/pasted-images/${second}\n/tmp/overdrive/pasted-images/${NAME}\n/tmp/overdrive/pasted-images/${second}`;

    expect(extractPastedImages(text)).toEqual({ text: '', names: [second, NAME] });
  });

  it('leaves other paths and texts as they are', () => {
    const text = 'compare /tmp/screenshot.png with  C:\\images\\image-1.png  ';

    expect(extractPastedImages(text)).toEqual({ text, names: [] });
  });
});
