import type { Command } from '@backend/features/conversations';

/** What the text before the cursor asks to complete. */
export interface CompletionTrigger {
  kind: 'command' | 'file';
  /** What follows the / or the @. */
  query: string;
  /** Where the / or the @ is, the start of the text a choice replaces. */
  start: number;
}

/**
 * The completion the cursor is in: a command when the message starts with
 * a slash, a file after an @ that starts a word.
 */
export function findTrigger(text: string, cursor: number): CompletionTrigger | undefined {
  const before = text.slice(0, cursor);
  const command = /^\/([^\s/]*)$/.exec(before);
  if (command) {
    return { kind: 'command', query: command[1], start: 0 };
  }
  const file = /(?:^|\s)@([^\s@]*)$/.exec(before);
  if (file) {
    return { kind: 'file', query: file[1], start: cursor - file[1].length - 1 };
  }
  return undefined;
}

/**
 * The files that best match a query, folders ending with a slash. A file
 * whose name starts with the query comes first, then one whose path holds
 * it, then one whose path holds its letters in order. Without a query, the
 * top of the worktree shows.
 */
export function rankFiles(files: readonly string[], query: string, limit: number): string[] {
  const wanted = query.toLowerCase();
  if (wanted === '') {
    return files.filter((path) => depth(path) === 0).slice(0, limit);
  }
  const scored: { path: string; score: number }[] = [];
  for (const path of files) {
    const score = fileScore(path.toLowerCase(), wanted);
    if (score > 0) {
      scored.push({ path, score });
    }
  }
  return scored
    .sort((first, second) => second.score - first.score || first.path.length - second.path.length)
    .slice(0, limit)
    .map((entry) => entry.path);
}

function fileScore(path: string, query: string): number {
  const name = baseName(path);
  if (path.startsWith(query)) {
    // Typing a path from the root: its entries one level down come first.
    return 500 - (depth(path) - depth(query)) * 10;
  }
  if (name.startsWith(query)) {
    return 400;
  }
  if (name.includes(query)) {
    return 300;
  }
  if (path.includes(query)) {
    return 200;
  }
  return inOrder(path, query) ? 100 : 0;
}

/** The commands that match a query, those whose name starts with it first. */
export function rankCommands(
  commands: readonly Command[],
  query: string,
  limit: number,
): Command[] {
  const wanted = query.toLowerCase();
  const score = (command: Command): number => {
    const name = command.name.toLowerCase();
    if (name.startsWith(wanted)) {
      return 4;
    }
    if (name.split(/[:-]/).some((word) => word.startsWith(wanted))) {
      return 3;
    }
    if (name.includes(wanted)) {
      return 2;
    }
    return command.description.toLowerCase().includes(wanted) ? 1 : 0;
  };
  return commands
    .map((command, index) => ({ command, index, score: score(command) }))
    .filter((entry) => entry.score > 0)
    .sort((first, second) => second.score - first.score || first.index - second.index)
    .slice(0, limit)
    .map((entry) => entry.command);
}

/** The name of a file or folder, without the folders around it. */
export function baseName(path: string): string {
  const trimmed = path.endsWith('/') ? path.slice(0, -1) : path;
  return trimmed.slice(trimmed.lastIndexOf('/') + 1) + (path.endsWith('/') ? '/' : '');
}

/** The folder a file or folder is in, ending with a slash, empty at the top. */
export function folderOf(path: string): string {
  const trimmed = path.endsWith('/') ? path.slice(0, -1) : path;
  return trimmed.slice(0, trimmed.lastIndexOf('/') + 1);
}

function depth(path: string): number {
  return (path.endsWith('/') ? path.slice(0, -1) : path).split('/').length - 1;
}

function inOrder(text: string, letters: string): boolean {
  let position = 0;
  for (const letter of letters) {
    position = text.indexOf(letter, position);
    if (position < 0) {
      return false;
    }
    position++;
  }
  return true;
}

/**
 * Whether a message is a command that opens a screen of the agent in its
 * terminal, such as the picker of /resume, which the chat cannot show. With
 * an argument, as in "/model opus", the command answers on its own.
 */
export function opensInTerminal(message: string, commands: readonly Command[]): boolean {
  const match = /^\/(\S+)$/.exec(message.trim());
  return (
    match !== null && commands.some((command) => command.name === match[1] && command.interactive)
  );
}
