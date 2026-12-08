import { Injectable, computed, signal } from '@angular/core';
import type { NotificationsChangedEvent } from '@backend/domain';
import { Service as NotificationsService, type Entry } from '@backend/features/notifications';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

/**
 * The notifications kept by the backend, newest first, for the bell of the
 * title bar: every one, whether the system showed it or not.
 */
@Injectable({ providedIn: 'root' })
export class NotificationHistoryStore {
  readonly entries = signal<Entry[]>([]);
  /** The entries not read yet; the backend counts them, the list may be stale. */
  readonly unread = signal(0);
  readonly hasEntries = computed(() => this.entries().length > 0);

  constructor() {
    if (!inDesktopHost()) {
      return;
    }
    onRuntimeEvent<NotificationsChangedEvent>('notifications:changed', (event) => {
      this.unread.set(event.unread);
      void this.load();
    });
    void this.load();
  }

  async load(): Promise<void> {
    try {
      const entries = (await NotificationsService.History()) ?? [];
      this.entries.set(entries);
      this.unread.set(entries.filter((entry) => !entry.read).length);
    } catch {
      // An unreadable history leaves the bell as it was until the next change.
    }
  }

  /** Marks one entry read; without one, every entry. */
  async markRead(entry?: Entry): Promise<void> {
    if (entry?.read) {
      return;
    }
    await NotificationsService.MarkRead(entry?.id ?? '');
  }

  async clear(): Promise<void> {
    await NotificationsService.ClearHistory();
  }
}
