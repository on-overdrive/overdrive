import { inject, Injectable, signal } from '@angular/core';
import { ContextMenuStore } from '@core/dialogs/context-menu-store';

/** How long the pointer rests on a button before its shortcut shows. */
export const SHOW_DELAY_MILLISECONDS = 800;
/** How long after a popup the next button shows its own without waiting. */
const NEIGHBOUR_MILLISECONDS = 300;

/** The action of a button and its shortcut. */
export interface ShortcutPopupContent {
  action: string;
  shortcut: string;
}

/** The popup on screen and the button it belongs to. */
export interface ShownShortcutPopup extends ShortcutPopupContent {
  button: HTMLButtonElement;
}

/**
 * Shows the shortcut of the button under the pointer, one at a time, once the
 * pointer rests there. A press, a key or scrolling the button puts it away
 * until the pointer comes back; they are only observed, never taken.
 */
@Injectable({ providedIn: 'root' })
export class ShortcutPopupStore {
  readonly shown = signal<ShownShortcutPopup | undefined>(undefined);

  private readonly contextMenu = inject(ContextMenuStore);
  private button?: HTMLButtonElement;
  private timer?: ReturnType<typeof setTimeout>;
  private stopWatching?: AbortController;
  private lastLeftAt = -Infinity;

  /** The pointer came on a button; its content is read when the popup shows. */
  enter(button: HTMLButtonElement, content: () => ShortcutPopupContent | undefined): void {
    this.dismiss();
    this.button = button;
    this.watch();
    const followsAnother = Date.now() - this.lastLeftAt < NEIGHBOUR_MILLISECONDS;
    if (followsAnother) {
      this.show(button, content());
    } else {
      this.timer = setTimeout(() => this.show(button, content()), SHOW_DELAY_MILLISECONDS);
    }
  }

  /** The pointer left the button, or the button left the page. */
  leave(button: HTMLButtonElement): void {
    if (button !== this.button) {
      return;
    }
    if (this.shown()) {
      this.lastLeftAt = Date.now();
    }
    this.dismiss();
  }

  private show(button: HTMLButtonElement, content: ShortcutPopupContent | undefined): void {
    const menuOpen =
      this.contextMenu.menu() !== undefined || button.getAttribute('aria-expanded') === 'true';
    if (content && !button.disabled && !menuOpen) {
      this.shown.set({ button, ...content });
    }
  }

  private dismiss(): void {
    clearTimeout(this.timer);
    this.stopWatching?.abort();
    this.button = undefined;
    this.shown.set(undefined);
  }

  /** On the window and in capture, before a shortcut or a menu stops the event. */
  private watch(): void {
    this.stopWatching = new AbortController();
    const options = { capture: true, passive: true, signal: this.stopWatching.signal };
    const dismiss = () => this.dismiss();
    window.addEventListener('pointerdown', dismiss, options);
    window.addEventListener('keydown', dismiss, options);
    window.addEventListener('blur', dismiss, options);
    window.addEventListener('scroll', (event) => this.dismissOnScroll(event), options);
  }

  /** What scrolls elsewhere, such as the answer of an agent, leaves the button in place. */
  private dismissOnScroll(event: Event): void {
    if (event.target instanceof Node && event.target.contains(this.button ?? null)) {
      this.dismiss();
    }
  }
}
