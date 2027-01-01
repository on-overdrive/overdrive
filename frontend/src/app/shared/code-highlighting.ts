// The grammars, loaded with the first coloured code so the window opens faster.
import { LanguageDescription } from '@codemirror/language';
import { languages } from '@codemirror/language-data';
import { highlightTree } from '@lezer/highlight';
import { HIGHLIGHT_STYLE, REVIEW_HIGHLIGHT_STYLE } from './code-editor-setup';

/** A part of a line with the classes that colour it, empty for plain text. */
export interface ColoredText {
  text: string;
  classes: string;
}

/** Beyond this many characters, a block of code stays plain to show at once. */
const MAXIMUM_CHARACTERS = 50_000;
/** Names of the shell in Markdown that its grammar does not know. */
const SHELL_NAMES = ['console', 'shell-session', 'shellsession', 'terminal'];
/** Names of plain text, whose file extension belongs to LaTeX. */
const PLAIN_NAMES = ['text', 'plaintext'];
/** A command to type, after the prompt of a shell or the "!" of an agent. */
const COMMAND_PROMPT = /^\s*[!$] \S/;

const STYLES = [HIGHLIGHT_STYLE, REVIEW_HIGHLIGHT_STYLE];
let stylesAdded = false;

/**
 * Colours a block of code in the language its Markdown names, or as a shell
 * when it names none and starts with a prompt. Empty when it stays plain.
 */
export async function colorCode(language: string, text: string): Promise<ColoredText[]> {
  const description = describeLanguage(language, text);
  if (!description || text.length > MAXIMUM_CHARACTERS) {
    return [];
  }
  const { parser } = (await description.load()).language;
  addStyles();
  const lines = colorLines(text.split('\n'), parser.parse(text));
  return lines.flatMap((line, index) =>
    index === 0 ? line : [{ text: '\n', classes: '' }, ...line],
  );
}

/** The grammar of a language given by its name, such as "bash", or its file extension, such as "py". */
function describeLanguage(language: string, text: string): LanguageDescription | null {
  let name = language.toLowerCase();
  if (SHELL_NAMES.includes(name) || (!name && COMMAND_PROMPT.test(text))) {
    name = 'shell';
  }
  return name && !PLAIN_NAMES.includes(name)
    ? (LanguageDescription.matchLanguageName(languages, name, false) ??
        LanguageDescription.matchFilename(languages, `code.${name}`))
    : null;
}

/** Cuts the coloured ranges of a whole text at the ends of its lines. */
export function colorLines(
  texts: string[],
  tree: Parameters<typeof highlightTree>[0],
): ColoredText[][] {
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
export function addStyles(): void {
  if (stylesAdded) {
    return;
  }
  stylesAdded = true;
  const element = document.createElement('style');
  element.textContent = STYLES.map((style) => style.module?.getRules() ?? '').join('\n');
  document.head.append(element);
}
