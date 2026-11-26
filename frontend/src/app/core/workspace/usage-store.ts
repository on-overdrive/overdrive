import { computed, Injectable, signal } from '@angular/core';
import type { AgentUsage, UsageWindow } from '@backend/domain';
import { Service as UsageService } from '@backend/features/usage';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';

const EXPIRY_CHECK_MILLISECONDS = 60_000;

/**
 * What Claude Code reports through its status line: the context window of
 * each task and the five hour and seven day limits of the account.
 */
@Injectable({ providedIn: 'root' })
export class UsageStore {
  readonly byTask = signal<Record<string, AgentUsage>>({});
  readonly fiveHour = signal<UsageWindow | undefined>(undefined);
  readonly sevenDay = signal<UsageWindow | undefined>(undefined);
  private readonly now = signal(Date.now());

  readonly currentFiveHour = computed(() => activeWindow(this.fiveHour(), this.now()));
  readonly currentSevenDay = computed(() => activeWindow(this.sevenDay(), this.now()));

  constructor() {
    void this.load();
    onRuntimeEvent<AgentUsage>('usage:changed', (usage) => this.record(usage));
    setInterval(() => this.now.set(Date.now()), EXPIRY_CHECK_MILLISECONDS);
  }

  forTask(taskId: string): AgentUsage | undefined {
    return this.byTask()[taskId];
  }

  private async load(): Promise<void> {
    if (!inDesktopHost()) {
      return;
    }
    const snapshot = await UsageService.Current();
    (snapshot.tasks ?? []).forEach((usage) => this.record(usage));
    this.fiveHour.set(snapshot.account.fiveHour ?? undefined);
    this.sevenDay.set(snapshot.account.sevenDay ?? undefined);
  }

  private record(usage: AgentUsage): void {
    this.byTask.update((byTask) => ({ ...byTask, [usage.taskId]: usage }));
    if (usage.fiveHour) {
      this.fiveHour.set(usage.fiveHour);
    }
    if (usage.sevenDay) {
      this.sevenDay.set(usage.sevenDay);
    }
  }
}

/** A window whose reset time passed no longer applies. */
function activeWindow(window: UsageWindow | undefined, now: number): UsageWindow | undefined {
  return window && new Date(window.resetsAt).getTime() > now ? window : undefined;
}
