import { computed, Injectable, signal } from '@angular/core';
import type { AgentUsage, UsageWindow } from '@backend/domain';
import { Service as UsageService } from '@backend/features/usage';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { usagePace, type UsagePace } from '@shared/usage-pace';

const EXPIRY_CHECK_MILLISECONDS = 60_000;
/** Whether the meters of the limits show the pace; kept on this computer. */
const PACE_COLORS_STORAGE_KEY = 'overdrive.usage.paceColors';

/**
 * What Claude Code reports through its status line: the context window of
 * each agent and the five hour and seven day limits of the account.
 */
@Injectable({ providedIn: 'root' })
export class UsageStore {
  readonly byAgent = signal<Record<string, AgentUsage>>({});
  readonly fiveHour = signal<UsageWindow | undefined>(undefined);
  readonly sevenDay = signal<UsageWindow | undefined>(undefined);
  private readonly now = signal(Date.now());
  /** Colors the meters of the limits green, orange or red by the pace of use. */
  readonly paceColors = signal(readPaceColors());

  readonly currentFiveHour = computed(() => activeWindow(this.fiveHour(), this.now()));
  readonly currentSevenDay = computed(() => activeWindow(this.sevenDay(), this.now()));

  constructor() {
    void this.load();
    onRuntimeEvent<AgentUsage>('usage:changed', (usage) => this.record(usage));
    setInterval(() => this.now.set(Date.now()), EXPIRY_CHECK_MILLISECONDS);
  }

  setPaceColors(enabled: boolean): void {
    this.paceColors.set(enabled);
    try {
      localStorage.setItem(PACE_COLORS_STORAGE_KEY, String(enabled));
    } catch {
      // Without storage, the choice lasts until the window closes.
    }
  }

  /** The pace of a limit, when the meters show it. */
  paceOf(window: UsageWindow, windowMilliseconds: number): UsagePace | undefined {
    return this.paceColors()
      ? usagePace(window.usedPercentage, window.resetsAt, windowMilliseconds, this.now())
      : undefined;
  }

  /** The usage of an agent, or of the agent of the task that reported last. */
  forAgent(taskId: string, agentId: string): AgentUsage | undefined {
    const byAgent = this.byAgent();
    if (byAgent[agentId]) {
      return byAgent[agentId];
    }
    return Object.values(byAgent)
      .filter((usage) => usage.taskId === taskId)
      .sort(
        (first, second) =>
          new Date(second.updatedAt).getTime() - new Date(first.updatedAt).getTime(),
      )[0];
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
    this.byAgent.update((byAgent) => ({ ...byAgent, [usage.agentId || usage.taskId]: usage }));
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

function readPaceColors(): boolean {
  try {
    return localStorage.getItem(PACE_COLORS_STORAGE_KEY) === 'true';
  } catch {
    return false;
  }
}
