import { Injectable, signal } from '@angular/core';
import type { IconName } from '@shared/icon/icon';

/** Space between a menu and the element it opened from. */
export const MENU_GAP_PIXELS = 4;

/** An entry of a context menu; a separator has no label. */
export interface MenuItem {
  label?: string;
  icon?: IconName;
  hint?: string;
  disabled?: boolean;
  tone?: 'neutral' | 'danger';
  /** The filter the item belongs to; an item without one shows under every filter. */
  group?: string;
  run?: () => void;
  /** A submenu, shown beside the item on hover or click, instead of running it. */
  items?: MenuItem[];
}

/** A filter of a menu, keeping the items of one group. */
export interface MenuFilter {
  group: string;
  label: string;
}

/** How a menu behaves beyond its items. */
export interface MenuOptions {
  /** Shows a field that filters the items by label and hint, such as for a long list of branches. */
  searchPlaceholder?: string;
  /** Filters shown under the search field, after one that keeps every item. */
  filters?: MenuFilter[];
}

/** The open menu and where it shows. */
export interface OpenMenu extends MenuOptions {
  items: MenuItem[];
  x: number;
  y: number;
  /** The top of the element it opened from, when there is one: the menu opens over it for lack of room under. */
  anchorTop?: number;
  /** The button the keyboard opened it from: the focus goes to the menu, then back there. */
  opener?: HTMLElement;
}

/** Shows one menu at a time, at the pointer or under a button. */
@Injectable({ providedIn: 'root' })
export class ContextMenuStore {
  readonly menu = signal<OpenMenu | undefined>(undefined);

  /** Opens the menu at the pointer of a right click. */
  openAt(event: MouseEvent, items: MenuItem[]): void {
    event.preventDefault();
    event.stopPropagation();
    this.menu.set({ items, x: event.clientX, y: event.clientY });
  }

  /** Opens the menu under the element that was clicked. */
  openBelow(event: MouseEvent, items: MenuItem[], options: MenuOptions = {}): void {
    event.stopPropagation();
    const element = event.currentTarget as HTMLElement;
    this.openUnder(element, items, options);
    // A click without a pointer comes from Enter or the space bar.
    if (event.detail === 0) {
      this.menu.update((menu) => menu && { ...menu, opener: element });
    }
  }

  /**
   * Opens the menu under an element, for a menu whose items are read after
   * the click: the event no longer has its target by then.
   */
  openUnder(element: HTMLElement, items: MenuItem[], options: MenuOptions = {}): void {
    const bounds = element.getBoundingClientRect();
    this.menu.set({
      ...options,
      items,
      x: bounds.left,
      y: bounds.bottom + MENU_GAP_PIXELS,
      anchorTop: bounds.top,
    });
  }

  close(): void {
    this.menu.set(undefined);
  }
}
