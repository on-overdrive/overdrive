import { Terminal } from '@xterm/xterm';
import { describe, expect, it } from 'vitest';
import { readPromptSuggestion } from './prompt-suggestion';

const RULE = '─'.repeat(40);
const FAINT = '\x1b[2m';
const PLAIN = '\x1b[22m';

async function suggestionIn(prompt: string): Promise<string> {
  const terminal = new Terminal({ cols: 40, rows: 12, allowProposedApi: true });
  const screen = `● Done\r\n\r\n${RULE}\r\n${prompt}\r\n${RULE}\r\n  ${FAINT}auto mode on${PLAIN}`;
  await new Promise<void>((resolve) => terminal.write(screen, resolve));
  const suggestion = readPromptSuggestion(terminal);
  terminal.dispose();
  return suggestion;
}

describe('readPromptSuggestion', () => {
  it('reads the faint text of the prompt', async () => {
    expect(await suggestionIn(`❯ ${FAINT}create it and run${PLAIN}`)).toBe('create it and run');
  });

  it('reads it under the cursor, and over several lines', async () => {
    expect(await suggestionIn(`❯ \x1b[7mc\x1b[27m${FAINT}reate it${PLAIN}`)).toBe('create it');
    expect(await suggestionIn(`❯ ${FAINT}create it,\r\n  then run it${PLAIN}`)).toBe(
      'create it, then run it',
    );
  });

  it('reads none in an empty prompt, a typed message or the first example', async () => {
    expect(await suggestionIn('❯ ')).toBe('');
    expect(await suggestionIn('❯ \x1b[7m \x1b[27m')).toBe('');
    expect(await suggestionIn('❯ my own message')).toBe('');
    expect(await suggestionIn(`❯ ${FAINT}Try "create a util logging.py"${PLAIN}`)).toBe('');
  });

  it('leaves a message sent earlier out', async () => {
    expect(await suggestionIn(`> ${FAINT}create it${PLAIN}`)).toBe('');
  });
});
