import { effect, Injectable, signal } from '@angular/core';

const WIDTH_STORAGE_KEY = 'overdrive.factory-side-width';

/** Width limits of the panel beside the graph, in pixels. */
export const SIDE_WIDTH = { minimum: 260, default: 340, maximum: 720 };

/** How wide the user made the panel beside the graph. */
@Injectable({ providedIn: 'root' })
export class SideWidthStore {
  readonly width = signal(readWidth());

  constructor() {
    effect(() => {
      try {
        localStorage.setItem(WIDTH_STORAGE_KEY, String(this.width()));
      } catch {
        // The width lasts until the window closes.
      }
    });
  }

  /** The handle sits left of the panel: dragging left widens it. */
  resize(delta: number): void {
    this.width.update((width) => clamp(width - delta));
  }

  reset(): void {
    this.width.set(SIDE_WIDTH.default);
  }
}

function clamp(width: number): number {
  return Math.min(SIDE_WIDTH.maximum, Math.max(SIDE_WIDTH.minimum, width));
}

function readWidth(): number {
  try {
    const width = Number(localStorage.getItem(WIDTH_STORAGE_KEY));
    return width > 0 ? clamp(width) : SIDE_WIDTH.default;
  } catch {
    return SIDE_WIDTH.default;
  }
}
