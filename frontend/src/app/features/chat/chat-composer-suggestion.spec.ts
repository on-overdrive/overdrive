import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ChatComposer } from './chat-composer/chat-composer';

describe('the suggestion in the ChatComposer', () => {
  let fixture: ComponentFixture<ChatComposer>;

  beforeEach(async () => {
    vi.stubGlobal('_wails', undefined);
    fixture = TestBed.createComponent(ChatComposer);
    fixture.componentRef.setInput('taskId', 'task');
    fixture.componentRef.setInput('terminalId', 'task:agent');
    fixture.componentRef.setInput('promptSuggestion', 'run the tests');
    await fixture.whenStable();
  });

  afterEach(() => {
    fixture.destroy();
    vi.unstubAllGlobals();
  });

  const field = () => (fixture.nativeElement as HTMLElement).querySelector('textarea')!;
  const pressTab = () => {
    const event = new KeyboardEvent('keydown', { key: 'Tab', cancelable: true });
    field().dispatchEvent(event);
    return event;
  };

  it('shows in the empty field, and Tab writes it there without sending it', async () => {
    const sent = vi.fn();
    fixture.componentInstance.sent.subscribe(sent);
    expect(field().placeholder).toBe('run the tests');

    expect(pressTab().defaultPrevented).toBe(true);
    await fixture.whenStable();
    expect(field().value).toBe('run the tests');
    expect(sent).not.toHaveBeenCalled();
    expect(fixture.nativeElement.querySelector('.take-suggestion')).toBeNull();
  });

  it('leaves Tab alone without a suggestion, or with a message begun', () => {
    field().value = 'mine';
    expect(pressTab().defaultPrevented).toBe(false);

    field().value = '';
    fixture.componentRef.setInput('promptSuggestion', '');
    expect(pressTab().defaultPrevented).toBe(false);
  });
});
