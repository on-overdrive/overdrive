import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ComposerCompletion } from './composer-completion';

describe('ComposerCompletion', () => {
  let completion: ComposerCompletion;

  beforeEach(() => {
    vi.stubGlobal('_wails', undefined);
    completion = new ComposerCompletion(
      { taskId: () => 'task', terminalId: () => 'task:agent', provider: () => 'claude-code' },
      () => undefined,
    );
  });

  afterEach(() => vi.unstubAllGlobals());

  it('offers the folder above at the top of the worktree', () => {
    completion.show({ kind: 'file', start: 0, query: '' });

    expect(completion.suggestions().map((suggestion) => suggestion.key)).toEqual(['../']);
    expect(completion.chosen()?.continues).toBe(true);
  });

  it('moves the highlight around the list, and back to the top for another query', () => {
    completion.show({ kind: 'file', start: 0, query: '' });
    completion.suggestions.set([
      ...completion.suggestions(),
      { ...completion.suggestions()[0], key: 'second' },
    ]);

    completion.move(-1);
    expect(completion.active()).toBe(1);
    completion.move(1);
    expect(completion.active()).toBe(0);

    completion.move(1);
    completion.show({ kind: 'file', start: 0, query: 'src' });
    expect(completion.active()).toBe(0);
  });

  it('closes without a trigger', () => {
    completion.show({ kind: 'file', start: 0, query: '' });
    completion.close();

    expect(completion.trigger()).toBeUndefined();
    expect(completion.suggestions()).toEqual([]);
  });
});
