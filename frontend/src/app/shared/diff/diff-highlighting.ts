// The grammars, loaded with the first diff so the window opens faster.
import { LanguageDescription } from '@codemirror/language';
import { languages } from '@codemirror/language-data';
import { DiffLineKind, type Hunk } from '@backend/domain';
import { addStyles, colorLines, type ColoredText } from '../code-highlighting';

/** Beyond this many characters, as in a lock file, a diff stays plain to show at once. */
const MAXIMUM_CHARACTERS = 300_000;

/**
 * Colours the lines of each hunk, as the editor does for a file of this name.
 * Empty for an unknown kind of file or a diff too large.
 */
export async function colorHunks(path: string, hunks: Hunk[]): Promise<ColoredText[][][]> {
  const description = LanguageDescription.matchFilename(languages, path.split('/').pop() ?? '');
  const characters = hunks
    .flatMap((hunk) => hunk.lines ?? [])
    .reduce((sum, line) => sum + line.content.length, 0);
  if (!description || characters > MAXIMUM_CHARACTERS) {
    return [];
  }
  const { parser } = (await description.load()).language;
  addStyles();
  return hunks.map((hunk) => {
    const lines = hunk.lines ?? [];
    const colored: ColoredText[][] = [];
    // Each side is read on its own: together, they are not a valid text.
    for (const otherSide of [
      DiffLineKind.DiffLineKindAddition,
      DiffLineKind.DiffLineKindDeletion,
    ]) {
      const indexes = [...lines.keys()].filter((index) => lines[index].kind !== otherSide);
      const texts = indexes.map((index) => lines[index].content);
      const tree = parser.parse(texts.join('\n'));
      colorLines(texts, tree).forEach((line, position) => (colored[indexes[position]] = line));
    }
    return colored;
  });
}
