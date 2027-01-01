import { effect, Injectable, signal, type Signal } from '@angular/core';

const WIDTH_STORAGE_KEY = 'overdrive.factory-side-width';
const ORDER_STORAGE_KEY = 'overdrive.factory-side-first';

/** Width limits of the panel beside the graph, in pixels. */
export const SIDE_WIDTH = { minimum: 260, default: 340, maximum: 720 };

/** How the user arranged the islands of the factory: the graph and the panel beside it. */
@Injectable({ providedIn: 'root' })
export class IslandsStore {
  readonly sideWidth = signal(readWidth());
  /** Whether the panel comes before the graph, in the direction of the language. */
  readonly sideFirst = signal(read(ORDER_STORAGE_KEY) === 'true');

  constructor() {
    keep(WIDTH_STORAGE_KEY, this.sideWidth);
    keep(ORDER_STORAGE_KEY, this.sideFirst);
  }

  /** Follows the handle between the islands, which went to the right by some pixels. */
  resize(delta: number): void {
    const rightToLeft = document.documentElement.dir === 'rtl';
    const sideOnTheLeft = this.sideFirst() !== rightToLeft;
    this.sideWidth.update((width) => clamp(sideOnTheLeft ? width + delta : width - delta));
  }

  reset(): void {
    this.sideWidth.set(SIDE_WIDTH.default);
  }

  swap(): void {
    this.sideFirst.update((first) => !first);
  }
}

function clamp(width: number): number {
  return Math.min(SIDE_WIDTH.maximum, Math.max(SIDE_WIDTH.minimum, width));
}

function readWidth(): number {
  const width = Number(read(WIDTH_STORAGE_KEY));
  return width > 0 ? clamp(width) : SIDE_WIDTH.default;
}

function read(key: string): string | null {
  try {
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

function keep(key: string, value: Signal<unknown>): void {
  effect(() => {
    try {
      localStorage.setItem(key, String(value()));
    } catch {
      // The arrangement lasts until the window closes.
    }
  });
}
