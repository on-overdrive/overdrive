import { Injectable, signal } from '@angular/core';
import type { SubagentsChangedEvent } from '@backend/domain';
import { Service as NotificationsService } from '@backend/features/notifications';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

/** How many subagents the agents of each task run, as their hooks report it. */
@Injectable({ providedIn: 'root' })
export class SubagentsStore {
  /** The subagents at work, by task ID; a task without any is left out. */
  readonly counts = signal<Record<string, number>>({});

  constructor() {
    if (!inDesktopHost()) {
      return;
    }
    onRuntimeEvent<SubagentsChangedEvent>('subagents:changed', (event) =>
      this.counts.update((counts) => {
        const next = { ...counts };
        if (event.count > 0) {
          next[event.taskId] = event.count;
        } else {
          delete next[event.taskId];
        }
        return next;
      }),
    );
    void NotificationsService.Subagents().then((counts) => {
      const known = Object.fromEntries(
        Object.entries(counts ?? {}).filter((entry): entry is [string, number] => !!entry[1]),
      );
      this.counts.update((current) => ({ ...known, ...current }));
    });
  }

  countOf(taskId: string): number {
    return this.counts()[taskId] ?? 0;
  }
}
