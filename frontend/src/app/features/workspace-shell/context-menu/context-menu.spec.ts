import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { ContextMenuStore, type MenuItem } from '@core/dialogs/context-menu-store';
import { ContextMenu } from './context-menu';

describe('ContextMenu', () => {
  const run = vi.fn();
  const items: MenuItem[] = [
    { label: 'First', run },
    {},
    { label: 'Off', disabled: true },
    { label: 'Last', run },
  ];
  let fixture: ComponentFixture<ContextMenu>;
  let opener: HTMLButtonElement;
  const focused = () => document.activeElement?.textContent?.trim();

  beforeEach(() => {
    run.mockReset();
    fixture = TestBed.createComponent(ContextMenu);
    opener = document.createElement('button');
    document.body.append(opener, fixture.nativeElement as HTMLElement);
    opener.focus();
  });

  /** A click counts one press of the pointer, and none from the keyboard. */
  function open(presses: number): void {
    const store = TestBed.inject(ContextMenuStore);
    opener.onclick = (event) => store.openBelow(event, items);
    opener.dispatchEvent(new MouseEvent('click', { detail: presses }));
    fixture.detectChanges();
  }
  function press(key: string): void {
    const event = new KeyboardEvent('keydown', { key, bubbles: true });
    document.activeElement!.dispatchEvent(event);
    fixture.detectChanges();
  }

  it('takes the keyboard that opened it, and gives it back', () => {
    open(0);
    expect(focused()).toBe('First');
    press('ArrowDown');
    expect(focused()).toBe('Last');
    press('ArrowDown');
    expect(focused()).toBe('First');
    press('ArrowUp');
    expect(focused()).toBe('Last');
    press('Escape');
    expect(document.activeElement).toBe(opener);
  });

  it('runs the item the keyboard is on', () => {
    open(0);
    (document.activeElement as HTMLElement).click();
    fixture.detectChanges();
    expect(run).toHaveBeenCalledOnce();
    expect(document.activeElement).toBe(opener);
  });

  it('leaves the focus alone when the pointer opened it', () => {
    open(1);
    expect(document.activeElement).toBe(opener);
  });
});
