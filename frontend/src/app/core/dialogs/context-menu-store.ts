import { Injectable, signal } from '@angular/core';
import type { IconName } from '@shared/icon';

/** An entry of a context menu; a separator has no label. */
export interface MenuItem {
  label?: string;
  icon?: IconName;
  hint?: string;
  disabled?: boolean;
  tone?: 'neutral' | 'danger';
  run?: () => void;
}

/** The open menu and where it shows. */
export interface OpenMenu {
  items: MenuItem[];
  x: number;
  y: number;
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
  openBelow(event: MouseEvent, items: MenuItem[]): void {
    event.stopPropagation();
    this.openUnder(event.currentTarget as HTMLElement, items);
  }

  /**
   * Opens the menu under an element, for a menu whose items are read after
   * the click: the event no longer has its target by then.
   */
  openUnder(element: HTMLElement, items: MenuItem[]): void {
    const bounds = element.getBoundingClientRect();
    this.menu.set({ items, x: bounds.left, y: bounds.bottom + 4 });
  }

  close(): void {
    this.menu.set(undefined);
  }
}
