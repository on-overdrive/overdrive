import { Component, signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';
import { CommandRegistry } from '@core/shortcuts/command-registry';
import { SHOW_DELAY_MILLISECONDS } from '@core/shortcuts/shortcut-popup-store';
import { IconButton } from '@shared/icon-button/icon-button';
import { ShortcutPopupTrigger } from '@shared/shortcut-popup-trigger';
import { ShortcutPopup } from './shortcut-popup';

@Component({
  imports: [IconButton, ShortcutPopup, ShortcutPopupTrigger],
  template: `
    <div class="list">
      @if (present()) {
        <app-icon-button
          icon="sidebar"
          label="Toggle the side panel"
          command="panel.toggle"
          [disabled]="disabled()"
        />
      }
    </div>
    <div class="elsewhere"></div>
    <button type="button" class="leave" appShortcutPopup shortcut="Escape" action="Leave"></button>
    <app-icon-button class="plain" icon="more" label="More" />
    <app-shortcut-popup />
  `,
})
class Host {
  readonly present = signal(true);
  readonly disabled = signal(false);
}

describe('the popup of a shortcut', () => {
  let fixture: ComponentFixture<Host>;
  let registry: CommandRegistry;
  let run: ReturnType<typeof vi.fn<() => void>>;

  const host = () => fixture.nativeElement as HTMLElement;
  const button = (selector = '.list button') => host().querySelector<HTMLButtonElement>(selector)!;
  const popup = () => host().querySelector('.popup');
  /** The action of the popup, then its keys. */
  const shown = () =>
    [...(popup()?.querySelectorAll('span, kbd') ?? [])].map((element) => element.textContent);

  function point(type: 'pointerenter' | 'pointerleave', element = button()): void {
    element.dispatchEvent(new PointerEvent(type, { pointerType: 'mouse' }));
    TestBed.tick();
  }

  function pass(milliseconds: number): void {
    vi.advanceTimersByTime(milliseconds);
    TestBed.tick();
  }

  function rest(element = button()): void {
    point('pointerenter', element);
    pass(SHOW_DELAY_MILLISECONDS);
  }

  beforeEach(() => {
    vi.useFakeTimers();
    run = vi.fn<() => void>();
    registry = TestBed.inject(CommandRegistry);
    registry.register({
      identifier: 'panel.toggle',
      title: 'Toggle the panel',
      group: 'Panels',
      shortcut: 'Mod+B',
      run,
    });
    fixture = TestBed.createComponent(Host);
    document.body.append(host());
    TestBed.tick();
  });

  afterEach(() => {
    fixture.destroy();
    vi.useRealTimers();
    localStorage.clear();
  });

  it('shows the action and its keys once the pointer rested on the button', () => {
    point('pointerenter');
    pass(SHOW_DELAY_MILLISECONDS - 1);
    expect(popup()).toBeNull();
    pass(1);
    expect(shown()).toEqual(['Toggle the side panel', 'Ctrl', 'B']);
  });

  it('does not show when the pointer leaves before', () => {
    point('pointerenter');
    pass(SHOW_DELAY_MILLISECONDS - 1);
    point('pointerleave');
    pass(SHOW_DELAY_MILLISECONDS);
    expect(popup()).toBeNull();
  });

  it('follows a shortcut the user changes, even while it waits', () => {
    point('pointerenter');
    registry.changeShortcut('panel.toggle', 'Mod+Alt+Y');
    pass(SHOW_DELAY_MILLISECONDS);
    expect(shown()).toEqual(['Toggle the side panel', 'Ctrl', 'Alt', 'Y']);
  });

  it('gives the native title back to a button whose shortcut is turned off', () => {
    expect(button().title).toBe('');
    expect(button().getAttribute('aria-label')).toBe('Toggle the side panel');
    expect(button().getAttribute('aria-keyshortcuts')).toBe('Control+B');

    registry.changeShortcut('panel.toggle', '');
    TestBed.tick();
    rest();

    expect(popup()).toBeNull();
    expect(button().title).toBe('Toggle the side panel');
    expect(button().hasAttribute('aria-keyshortcuts')).toBe(false);
  });

  it('changes nothing for a button without a shortcut', () => {
    rest(button('.plain button'));
    expect(popup()).toBeNull();
    expect(button('.plain button').title).toBe('More');
  });

  it('leaves its title to a disabled button, whose shortcut does nothing', () => {
    fixture.componentInstance.disabled.set(true);
    TestBed.tick();
    rest();
    expect(popup()).toBeNull();
    expect(button().title).toBe('Toggle the side panel');
  });

  const dismissals = [
    { name: 'the pointer leaves', act: () => point('pointerleave') },
    {
      name: 'the button is pressed',
      act: () => button().dispatchEvent(new PointerEvent('pointerdown', { bubbles: true })),
    },
    { name: 'what holds the button scrolls', act: () => scroll('.list') },
    { name: 'the button leaves the page', act: () => fixture.componentInstance.present.set(false) },
  ];
  for (const { name, act } of dismissals) {
    it(`goes away when ${name}`, () => {
      rest();
      expect(popup()).not.toBeNull();
      act();
      pass(SHOW_DELAY_MILLISECONDS);
      expect(popup()).toBeNull();
    });
  }

  function scroll(selector: string): void {
    host().querySelector(selector)!.dispatchEvent(new Event('scroll'));
  }

  it('stays while something else scrolls', () => {
    rest();
    scroll('.elsewhere');
    TestBed.tick();
    expect(popup()).not.toBeNull();
  });

  it('goes away on a shortcut, which still runs its command', () => {
    rest();
    document.body.dispatchEvent(
      new KeyboardEvent('keydown', { key: 'b', ctrlKey: true, bubbles: true }),
    );
    TestBed.tick();
    expect(popup()).toBeNull();
    expect(run).toHaveBeenCalledOnce();
  });

  it('lets Escape through', () => {
    rest(button('.leave'));
    expect(shown()).toEqual(['Leave', 'Esc']);
    const listener = vi.fn();
    window.addEventListener('keydown', listener, { once: true });
    const event = new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true });
    document.body.dispatchEvent(event);
    TestBed.tick();
    expect(popup()).toBeNull();
    expect(listener).toHaveBeenCalledOnce();
    expect(event.defaultPrevented).toBe(false);
  });

  it('does not show while a menu is open', () => {
    button().setAttribute('aria-expanded', 'true');
    rest();
    expect(popup()).toBeNull();
    button().removeAttribute('aria-expanded');
    TestBed.inject(ContextMenuStore).openUnder(button(), []);
    rest();
    expect(popup()).toBeNull();
  });

  it('shows the next one at once on a neighbour, but waits again later', () => {
    rest();
    point('pointerleave');
    point('pointerenter', button('.leave'));
    expect(shown()).toEqual(['Leave', 'Esc']);

    point('pointerleave', button('.leave'));
    pass(1000);
    point('pointerenter');
    expect(popup()).toBeNull();
  });
});
