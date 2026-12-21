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

  it('tells what the only subagent at work runs with', async () => {
    const { element } = await shown([entry('one', true), entry('two', false)]);
    expect(element.querySelector('.runs-with')?.textContent).toBe('Haiku 5.5 · Low');
    expect(element.querySelector('.details')?.textContent).toBe('Explore · Haiku 5.5 · Low');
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
