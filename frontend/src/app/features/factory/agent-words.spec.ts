import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { LastWords } from '@backend/features/conversations';
import { AgentWords } from './agent-words';

describe('AgentWords', () => {
  /** What is said in each task; one whose agent cannot be read has none. */
  const said: Record<string, string> = { '1': 'Round down?', '2': 'Done.' };
  let held: Promise<void> | undefined;
  let failing = false;
  let words: AgentWords;

  beforeEach(() => {
    held = undefined;
    failing = false;
    vi.stubGlobal('_wails', {});
    vi.spyOn(globalThis, 'fetch').mockImplementation(async (_, options) => {
      const values = JSON.parse(String(options?.body)).args.args as string[];
      const [taskId, revision] = values;
      if (values.length === 1) {
        return Response.json(taskId !== '3');
      }
      if (taskId === '1') {
        await held;
      }
      if (failing) {
        return new Response('gone', { status: 500 });
      }
      const text = said[taskId];
      const changed = text !== undefined && revision !== text;
      return Response.json({
        supported: text !== undefined,
        revision: text ?? '',
        changed,
        text: changed ? text : '',
        toolUnderWay: false,
      } satisfies LastWords);
    });
    TestBed.configureTestingModule({ providers: [AgentWords] });
    words = TestBed.inject(AgentWords);
  });
  afterEach(() => {
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
  });

  it('reads what the agent last said, and keeps it when nothing changed', async () => {
    await words.follow('1');
    expect(words.text()).toBe('Round down?');
    await words.follow('1');
    expect(words.text()).toBe('Round down?');
    expect(words.readable()).toBe(true);
    expect(words.answerable()).toBe(true);
  });

  it('tells of an agent that cannot be read, nor written to', async () => {
    await words.follow('3');
    expect([words.readable(), words.answerable(), words.text()]).toEqual([false, false, '']);
  });

  it('never shows what the agent of the task before said', async () => {
    let release = (): void => undefined;
    held = new Promise((resolve) => (release = resolve));
    const first = words.follow('1');
    await words.follow('2');
    release();
    await first;
    expect(words.text()).toBe('Done.');
  });

  it('falls back on the state of the task when the reading fails', async () => {
    failing = true;
    await words.follow('1');
    expect([words.readable(), words.text()]).toEqual([false, '']);
  });
});
