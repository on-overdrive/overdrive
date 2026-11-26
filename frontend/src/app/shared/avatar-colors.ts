/** Colors offered for project avatars, readable with white letters. */
export const AVATAR_PALETTE = [
  '#e5484d',
  '#f76b15',
  '#d6a100',
  '#30a46c',
  '#12a594',
  '#0090ff',
  '#3e63dd',
  '#8e4ec6',
  '#d6409f',
  '#6f6e77',
] as const;

const DARK_TEXT = '#111418';
const LIGHT_TEXT = '#ffffff';
/** Luminance above which dark letters read better than white ones. */
const LUMINANCE_THRESHOLD = 0.6;

/** The color a project gets from its name, the same on every launch. */
export function defaultAvatarColor(name: string): string {
  let hash = 0;
  for (const character of name) {
    hash = (hash * 31 + character.codePointAt(0)!) >>> 0;
  }
  return AVATAR_PALETTE[hash % AVATAR_PALETTE.length];
}

/** The first letter or digit of a name, in upper case. */
export function defaultAvatarLetter(name: string): string {
  const first = [...name].find((character) => /[\p{L}\p{N}]/u.test(character));
  return (first ?? '?').toUpperCase();
}

/** White or dark letters, whichever reads better on the color. */
export function readableTextColor(background: string): string {
  const match = /^#([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})$/i.exec(background);
  if (!match) {
    return LIGHT_TEXT;
  }
  const [red, green, blue] = match.slice(1).map((channel) => parseInt(channel, 16) / 255);
  const luminance = 0.2126 * red + 0.7152 * green + 0.0722 * blue;
  return luminance > LUMINANCE_THRESHOLD ? DARK_TEXT : LIGHT_TEXT;
}
