import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ChatComposer } from './chat-composer/chat-composer';

describe('ChatComposer up arrow', () => {
  beforeEach(() => {
    vi.stubGlobal('_wails', undefined);
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  async function composer(queueEditable: boolean) {
    const fixture = TestBed.createComponent(ChatComposer);
    fixture.componentRef.setInput('taskId', 'task');
    fixture.componentRef.setInput('terminalId', 'task:agent');
    fixture.componentRef.setInput('provider', 'claude-code');
    fixture.componentRef.setInput('running', true);
    fixture.componentRef.setInput('queueEditable', queueEditable);
    await fixture.whenStable();
    const edited = vi.fn();
    fixture.componentInstance.queueEdited.subscribe(edited);
    const field = (fixture.nativeElement as HTMLElement).querySelector('textarea')!;
    const press = (key: string) =>
      field.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true, cancelable: true }));
    return { field, press, edited };
  }

  it('takes back the queued messages from an empty field', async () => {
    const { press, edited } = await composer(true);
    expect(press('ArrowUp')).toBe(false);
    expect(edited).toHaveBeenCalledTimes(1);
  });

  it('moves in the text when something is written', async () => {
    const { field, press, edited } = await composer(true);
    field.value = 'first line\nsecond';
    expect(press('ArrowUp')).toBe(true);
    expect(edited).not.toHaveBeenCalled();
  });

  it('does nothing without a queue', async () => {
    const { press, edited } = await composer(false);
    press('ArrowUp');
    expect(edited).not.toHaveBeenCalled();
  });
});
