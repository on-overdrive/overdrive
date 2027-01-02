import { Component, signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Excerpt } from './excerpt';

@Component({
  imports: [Excerpt],
  template: `<app-excerpt [lines]="2" [of]="task()"
    ><p>Long <a href="#">link</a></p></app-excerpt
  >`,
})
class Host {
  readonly task = signal('1');
}

describe('Excerpt', () => {
  afterEach(() => vi.unstubAllGlobals());

  async function show(height: number) {
    let measure = (): void => undefined;
    vi.stubGlobal(
      'ResizeObserver',
      class {
        constructor(callback: () => void) {
          measure = callback;
        }
        observe(): void {}
        disconnect(): void {}
      },
    );
    const fixture = TestBed.createComponent(Host);
    await fixture.whenStable();
    const host = fixture.nativeElement as HTMLElement;
    const shown = host.querySelector('.window')!;
    Object.defineProperty(shown, 'clientHeight', { value: 40 });
    Object.defineProperty(shown.firstElementChild, 'offsetHeight', { value: height });
    measure();
    await fixture.whenStable();
    return { fixture, host, button: () => host.querySelector('button') };
  }

  it('has no button for a text that fits', async () => {
    expect((await show(40)).button()).toBeNull();
  });

  it('unfolds a long text, and folds again for another one', async () => {
    const { fixture, host, button } = await show(200);
    expect(button()!.textContent!.trim()).toBe('Show more');
    button()!.click();
    await fixture.whenStable();
    expect(button()!.textContent!.trim()).toBe('Show less');
    expect(host.querySelector('.cut')).toBeNull();
    fixture.componentInstance.task.set('2');
    await fixture.whenStable();
    expect(host.querySelector('.cut')).not.toBeNull();
  });

  it('unfolds when the keyboard reaches a link that is cut', async () => {
    const { fixture, host, button } = await show(200);
    host.querySelector('a')!.dispatchEvent(new FocusEvent('focusin', { bubbles: true }));
    await fixture.whenStable();
    expect(button()!.getAttribute('aria-expanded')).toBe('true');
  });
});
