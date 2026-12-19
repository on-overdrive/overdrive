import type { McpServerDraft } from '@core/workspace/mcp-servers-store';

/** Splits a command line into words; quotes keep spaces in a word. */
export function splitCommandLine(line: string): string[] {
  const words: string[] = [];
  let word = '';
  let quote = '';
  let started = false;
  for (const character of line) {
    if (quote) {
      if (character === quote) {
        quote = '';
      } else {
        word += character;
      }
    } else if (character === '"' || character === "'") {
      quote = character;
      started = true;
    } else if (/\s/.test(character)) {
      if (started) {
        words.push(word);
        word = '';
        started = false;
      }
    } else {
      word += character;
      started = true;
    }
  }
  if (started) {
    words.push(word);
  }
  return words;
}

/** The command and its arguments written as a line, quoting what holds a space. */
export function joinCommandLine(command: string, args: string[]): string {
  return [command, ...args]
    .filter((word) => word !== '')
    .map((word) => (/[\s"']/.test(word) ? `"${word.replaceAll('"', '')}"` : word))
    .join(' ');
}

/** Reads one NAME=value per line; a line without a name is left out. */
export function parseKeyValues(text: string, separator: '=' | ':'): Record<string, string> {
  const pairs: Record<string, string> = {};
  for (const line of text.split('\n')) {
    const position = line.indexOf(separator);
    const name = (position < 0 ? line : line.slice(0, position)).trim();
    if (name !== '' && position >= 0) {
      pairs[name] = line.slice(position + 1).trim();
    }
  }
  return pairs;
}

/** Writes the pairs one per line, as parseKeyValues reads them. */
export function formatKeyValues(pairs: Record<string, string>, separator: '=' | ':'): string {
  const glue = separator === ':' ? ': ' : '=';
  return Object.entries(pairs)
    .map(([name, value]) => `${name}${glue}${value}`)
    .join('\n');
}

/** The name of a server: letters, digits, - and _, and not the name of Overdrive's own server. */
export type NameProblem = 'invalid' | 'reserved';

export function nameProblem(name: string): NameProblem | undefined {
  const trimmed = name.trim();
  if (trimmed === '') {
    return undefined;
  }
  if (!/^[A-Za-z0-9_-]+$/.test(trimmed)) {
    return 'invalid';
  }
  return trimmed.toLowerCase() === 'overdrive' ? 'reserved' : undefined;
}

/** Whether a draft can be saved: a name, and a command or an HTTP address. */
export function isComplete(draft: McpServerDraft): boolean {
  if (draft.name.trim() === '' || nameProblem(draft.name)) {
    return false;
  }
  return draft.transport === 'stdio'
    ? draft.command.trim() !== ''
    : /^https?:\/\/\S+$/.test(draft.url.trim());
}

/** Whether a check made at a time counts as just now. */
export function checkedJustNow(checkedAt: string, now = Date.now()): boolean {
  return now - new Date(checkedAt).getTime() < 60_000;
}
