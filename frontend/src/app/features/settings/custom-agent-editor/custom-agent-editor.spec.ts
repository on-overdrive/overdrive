import { describe, expect, it } from 'vitest';
import { splitCommandLine } from './custom-agent-editor';

describe('splitCommandLine', () => {
  it('keeps quoted arguments together', () => {
    expect(splitCommandLine(`aider --message "fix the bug" --yes`)).toEqual([
      'aider',
      '--message',
      'fix the bug',
      '--yes',
    ]);
  });
});
