import { describe, expect, it } from 'vitest';
import type { Message, SubagentRun } from '@backend/features/conversations';
import { subagentEntries } from './subagent-entries';

const started = (id: string, done: boolean): Message =>
  ({
    id: `message-${id}`,
    role: 'assistant',
    time: '',
    parts: [
      {
        kind: 'tool',
        text: '',
        tool: {
          id,
          name: 'Agent',
          done,
          subagent: { type: 'Explore', description: id, prompt: '', model: 'opus' },
        },
      },
    ],
  }) as unknown as Message;

const tokensOf = (total: number) => ({
  input: 0,
  output: total,
  cacheCreation: 0,
  cacheRead: 0,
  total,
});

const run = (callId: string, running: boolean, tokens = 0): SubagentRun => ({
  callId,
  subagentId: `agent-${callId}`,
  model: 'claude-haiku-5-5',
  effort: 'low',
  running,
  tokens: tokensOf(tokens),
});

describe('subagentEntries', () => {
  it('tells the model and the effort a subagent really runs with', () => {
    const [entry] = subagentEntries([started('one', false)], [run('one', true)], true);
    expect(entry).toMatchObject({ model: 'Haiku 5.5', effort: 'Low', subagentId: 'agent-one' });
  });

  it('shows the model asked for until the run is known', () => {
    const [entry] = subagentEntries([started('one', false)], [], true);
    expect(entry).toMatchObject({ model: 'Opus', effort: '', subagentId: '', running: true });
  });

  it('follows the run of a subagent in the background, whose call ended at once', () => {
    const running = (runs: SubagentRun[]) =>
      subagentEntries([started('one', true)], runs, false)[0].running;
    expect(running([run('one', true)])).toBe(true);
    expect(running([run('one', false)])).toBe(false);
    expect(running([])).toBe(false);
  });

  it('tells the tokens of a subagent, and flags one that used a lot', () => {
    const entryOf = (tokens: number) =>
      subagentEntries([started('one', true)], [run('one', false, tokens)], false)[0];
    expect(entryOf(0)).toMatchObject({ tokens: null, heavy: false });
    expect(entryOf(999_999)).toMatchObject({ tokens: { total: 999_999 }, heavy: false });
    expect(entryOf(1_000_000)).toMatchObject({ tokens: { total: 1_000_000 }, heavy: true });
  });

  it('takes a call cut short by a stopped agent as ended', () => {
    const [entry] = subagentEntries([started('one', false)], [run('one', true)], false);
    expect(entry.running).toBe(false);
  });
});
