import { Injectable, signal } from '@angular/core';

const HIDDEN_STORAGE_KEY = 'overdrive.status-bar.hidden';

/** The items of the status bar the user can hide, from left to right. */
export const STATUS_BAR_ITEMS = [
  { identifier: 'branch', label: 'Branch' },
  { identifier: 'scripts', label: 'Scripts' },
  { identifier: 'tunnels', label: 'SSH tunnels' },
  { identifier: 'plugins', label: 'Plugins' },
  { identifier: 'ports', label: 'Ports' },
  { identifier: 'usage', label: 'Plan usage' },
  { identifier: 'attention', label: 'Tasks that need you' },
  { identifier: 'remoteControl', label: 'Remote control' },
  { identifier: 'notifications', label: 'Notifications' },
  { identifier: 'stayAwake', label: 'Stay awake' },
] as const;

export type StatusBarItem = (typeof STATUS_BAR_ITEMS)[number]['identifier'];

/** Which items of the status bar the user hid, kept on this computer. */
@Injectable({ providedIn: 'root' })
export class StatusBarItemsStore {
  readonly hidden = signal<ReadonlySet<StatusBarItem>>(readHidden());

  isShown(item: StatusBarItem): boolean {
    return !this.hidden().has(item);
  }

  toggle(item: StatusBarItem): void {
    const hidden = new Set(this.hidden());
    if (!hidden.delete(item)) {
      hidden.add(item);
    }
    this.setHidden(hidden);
  }

  showAll(): void {
    this.setHidden(new Set());
  }

  private setHidden(hidden: ReadonlySet<StatusBarItem>): void {
    this.hidden.set(hidden);
    try {
      localStorage.setItem(HIDDEN_STORAGE_KEY, JSON.stringify([...hidden]));
    } catch {
      // Without storage, the choice lasts until the window closes.
    }
  }
}

function readHidden(): ReadonlySet<StatusBarItem> {
  try {
    const stored: unknown = JSON.parse(localStorage.getItem(HIDDEN_STORAGE_KEY) ?? '[]');
    const identifiers = STATUS_BAR_ITEMS.map((item) => item.identifier);
    return new Set(
      Array.isArray(stored) ? identifiers.filter((identifier) => stored.includes(identifier)) : [],
    );
  } catch {
    return new Set();
  }
}
