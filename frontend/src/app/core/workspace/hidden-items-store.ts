import { signal } from '@angular/core';

/** Which items of a part of the window the user hid, kept on this computer. */
export abstract class HiddenItemsStore<Item extends string> {
  readonly hidden = signal<ReadonlySet<Item>>(new Set());

  constructor(
    private readonly storageKey: string,
    identifiers: readonly Item[],
  ) {
    this.hidden.set(readHidden(storageKey, identifiers));
  }

  isShown(item: Item): boolean {
    return !this.hidden().has(item);
  }

  toggle(item: Item): void {
    const hidden = new Set(this.hidden());
    if (!hidden.delete(item)) {
      hidden.add(item);
    }
    this.setHidden(hidden);
  }

  showAll(): void {
    this.setHidden(new Set());
  }

  private setHidden(hidden: ReadonlySet<Item>): void {
    this.hidden.set(hidden);
    try {
      localStorage.setItem(this.storageKey, JSON.stringify([...hidden]));
    } catch {
      // Without storage, the choice lasts until the window closes.
    }
  }
}

function readHidden<Item extends string>(
  storageKey: string,
  identifiers: readonly Item[],
): ReadonlySet<Item> {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(storageKey) ?? '[]');
    return new Set(
      Array.isArray(stored) ? identifiers.filter((identifier) => stored.includes(identifier)) : [],
    );
  } catch {
    return new Set();
  }
}
