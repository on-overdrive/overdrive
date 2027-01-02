import { TestBed } from '@angular/core/testing';
import { setTransport } from '@wailsio/runtime';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { ChatSubagents } from './chat-subagents';
import type { SubagentEntry } from '../subagent-entries';

const entry = (key: string, running: boolean): SubagentEntry => ({
  key,
  call: { id: key, done: !running } as SubagentEntry['call'],
  description: key,
  type: 'Explore',
  model: 'Haiku 5.5',
  effort: 'Low',
  running,
  tokens: null,
  heavy: false,
  subagentId: `agent-${key}`,
});

describe('ChatSubagents', () => {
  afterEach(() => setTransport(null));

  async function shown(entries: SubagentEntry[]) {
    const fixture = TestBed.createComponent(ChatSubagents);
    fixture.componentRef.setInput('taskId', 'task');
    fixture.componentRef.setInput('terminalId', 'task:agent');
    fixture.componentRef.setInput('entries', entries);
    await fixture.whenStable();
    const element = fixture.nativeElement as HTMLElement;
    element.querySelector<HTMLButtonElement>('.pill')!.click();
    await fixture.whenStable();
    return { fixture, element };
  }

  it('closes with Escape wherever the focus is, and takes the key only while open', async () => {
    const { fixture, element } = await shown([entry('one', true)]);
    const escape = async () => {
      const event = new KeyboardEvent('keydown', {
        key: 'Escape',
        bubbles: true,
        cancelable: true,
      });
      document.body.dispatchEvent(event);
      await fixture.whenStable();
      return event.defaultPrevented;
    };
    expect(await escape()).toBe(true);
    expect(element.querySelector('.panel')).toBeNull();
    expect(await escape()).toBe(false);
  });

  it('tells what the only subagent at work runs with', async () => {
    const { element } = await shown([entry('one', true), entry('two', false)]);
    expect(element.querySelector('.runs-with')?.textContent).toBe('Haiku 5.5 · Low');
    expect(element.querySelector('.details')?.textContent).toBe('Explore · Haiku 5.5 · Low');
  });

  it('tells the tokens of each subagent, and warns of one at work that uses a lot', async () => {
    const tokens = {
      input: 0,
      output: 200_000,
      cacheCreation: 0,
      cacheRead: 1_000_000,
      total: 1_200_000,
    };
    const { fixture, element } = await shown([
      { ...entry('one', true), tokens, heavy: true },
      entry('two', false),
    ]);
    const shownTokens = element.querySelectorAll<HTMLElement>('.tokens');
    expect(shownTokens.length).toBe(1);
    expect(shownTokens[0].textContent).toContain('1.2M tokens');
    expect(shownTokens[0].title).toContain('Cache read 1M');
    expect(element.querySelector('.pill .heavy')).not.toBeNull();

    fixture.componentRef.setInput('entries', [{ ...entry('one', false), tokens, heavy: true }]);
    await fixture.whenStable();
    expect(element.querySelector('.tokens.heavy')).not.toBeNull();
    expect(element.querySelector('.pill .heavy')).toBeNull();
  });

  it('stops a subagent at work, and says it waits for its next action', async () => {
    const call = vi.fn().mockResolvedValue(null);
    setTransport({ call });
    const { fixture, element } = await shown([entry('one', true), entry('two', false)]);

    const buttons = element.querySelectorAll<HTMLButtonElement>('app-icon-button button');
    expect(buttons.length).toBe(1);
    buttons[0].click();
    await fixture.whenStable();

    expect(JSON.stringify(call.mock.calls)).toContain('agent-one');
    expect(element.querySelector('.stopping')).not.toBeNull();
    expect(element.querySelector('app-icon-button')).toBeNull();
  });
});
