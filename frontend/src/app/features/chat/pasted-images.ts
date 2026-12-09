/** The name the application gives an image pasted in a terminal or the chat. */
const PASTED_IMAGE_NAME = String.raw`image-[0-9a-f]{16}\.(?:png|jpg|gif|webp)`;

/**
 * The path of a pasted image as a message holds it: quoted on Windows when it
 * holds a space, its special characters escaped elsewhere.
 */
const PASTED_IMAGE_PATH = new RegExp(
  String.raw`"[^"\n]*[\\/]pasted-images[\\/](${PASTED_IMAGE_NAME})"|(?:\\.|[^\s"\\])*?[\\/]pasted-images[\\/](${PASTED_IMAGE_NAME})`,
  'g',
);

/** A message without the paths of its pasted images, and their names. */
export interface PastedImages {
  text: string;
  names: string[];
}

/**
 * Takes the paths of pasted images out of a message, so the chat shows the
 * images instead. An agent that attached an image keeps no path in the text.
 */
export function extractPastedImages(text: string): PastedImages {
  const names: string[] = [];
  const remaining = text.replace(PASTED_IMAGE_PATH, (_, quoted?: string, bare?: string) => {
    const name = quoted ?? bare ?? '';
    if (!names.includes(name)) {
      names.push(name);
    }
    return '';
  });
  if (names.length === 0) {
    return { text, names };
  }
  return {
    text: remaining
      .replace(/[ \t]+$/gm, '')
      .replace(/\n{3,}/g, '\n\n')
      .trim(),
    names,
  };
}
