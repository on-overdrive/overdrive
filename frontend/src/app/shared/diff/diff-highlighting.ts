// The grammars, loaded with the first diff so the window opens faster.
import { LanguageDescription } from '@codemirror/language';
import { languages } from '@codemirror/language-data';
import { highlightTree } from '@lezer/highlight';
import { DiffLineKind, type Hunk } from '@backend/domain';
import { HIGHLIGHT_STYLE, REVIEW_HIGHLIGHT_STYLE } from '../code-editor-setup';

/** A part of a line with the classes that colour it, empty for plain text. */
export interface ColoredText {
  text: string;
  classes: string;
}

/** Beyond this many characters, as in a lock file, a diff stays plain to show at once. */
const MAXIMUM_CHARACTERS = 300_000;

const STYLES = [HIGHLIGHT_STYLE, REVIEW_HIGHLIGHT_STYLE];
let stylesAdded = false;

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

/** Cuts the coloured ranges of a whole text at the ends of its lines. */
function colorLines(texts: string[], tree: Parameters<typeof highlightTree>[0]): ColoredText[][] {
  const colored: ColoredText[][] = texts.map(() => []);
  let line = 0;
  let lineStart = 0;
  let written = 0;
  const write = (until: number, classes: string): void => {
    while (line < texts.length) {
      const lineEnd = lineStart + texts[line].length;
      const end = Math.min(until, lineEnd);
      if (end > written) {
        const text = texts[line].slice(written - lineStart, end - lineStart);
        colored[line].push({ text, classes });
        written = end;
      }
      if (until <= lineEnd) {
        return;
      }
      line++;
      lineStart = lineEnd + 1;
      written = lineStart;
    }
  };
  highlightTree(tree, STYLES, (from, to, classes) => {
    write(from, '');
    write(to, classes);
  });
  write(Number.POSITIVE_INFINITY, '');
  return colored;
}

/** An editor adds these rules itself, but a diff may show before any editor. */
function addStyles(): void {
  if (stylesAdded) {
    return;
  }
  stylesAdded = true;
  const element = document.createElement('style');
  element.textContent = STYLES.map((style) => style.module?.getRules() ?? '').join('\n');
  document.head.append(element);
}
