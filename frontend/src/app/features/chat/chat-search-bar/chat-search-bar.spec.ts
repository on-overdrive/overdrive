import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ChatSearchBar } from './chat-search-bar';

describe('ChatSearchBar', () => {
  let fixture: ComponentFixture<ChatSearchBar>;
  let list: HTMLElement;

  beforeEach(async () => {
    // jsdom lays nothing out, and has no geometry for ranges.
    Range.prototype.getBoundingClientRect = () => new DOMRect(0, 0, 10, 10);
    list = document.body.appendChild(document.createElement('div'));
    list.innerHTML = '<app-chat-message><p>one two one</p></app-chat-message>';
    fixture = TestBed.createComponent(ChatSearchBar);
    document.body.append(fixture.nativeElement);
    fixture.componentRef.setInput('list', list);
    await fixture.whenStable();
  });

  afterEach(() => {
    fixture.destroy();
    list.remove();
    Reflect.deleteProperty(Range.prototype, 'getBoundingClientRect');
  });

  const field = () => (fixture.nativeElement as HTMLElement).querySelector('input')!;
  const count = () => fixture.nativeElement.querySelector('.count').textContent.trim();

  async function type(text: string): Promise<void> {
    field().value = text;
    field().dispatchEvent(new Event('input'));
    await fixture.whenStable();
  }

  async function press(key: string, shiftKey = false): Promise<void> {
    field().dispatchEvent(new KeyboardEvent('keydown', { key, shiftKey, bubbles: true }));
    await fixture.whenStable();
  }

  it('takes the keyboard and goes round the matches', async () => {
    expect(document.activeElement).toBe(field());
    await type('one');
    expect(count()).toBe('1/2');
    await press('Enter');
    expect(count()).toBe('2/2');
    await press('Enter');
    expect(count()).toBe('1/2');
    await press('Enter', true);
    expect(count()).toBe('2/2');
  });

  it('tells when nothing matches', async () => {
    await type('three');
    expect(count()).toBe('No match');
  });

  it('finds the messages that come while it shows, and stays on its match', async () => {
    await type('one');
    await press('Enter');
    list.insertAdjacentHTML('beforeend', '<app-chat-message><p>one</p></app-chat-message>');
    await vi.waitFor(async () => {
      await fixture.whenStable();
      expect(count()).toBe('2/3');
    });
  });

  it('closes with Escape', async () => {
    const closed = vi.fn();
    fixture.componentInstance.closed.subscribe(closed);
    await press('Escape');
    expect(closed).toHaveBeenCalledOnce();
  });
});
