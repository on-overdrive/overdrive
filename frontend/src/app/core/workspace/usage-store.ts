import { computed, Injectable, signal } from '@angular/core';
import type { AgentUsage, UsageWindow } from '@backend/domain';
import { Service as UsageService } from '@backend/features/usage';
import { inDesktopHost } from '@core/runtime/desktop-host';
import { onRuntimeEvent } from '@core/runtime/runtime-events';
import { usagePace, type PaceProjection, type UsagePace } from '@shared/usage-pace';

const EXPIRY_CHECK_MILLISECONDS = 60_000;
/**
 * How often the projections behind the colors are read again: each reads the
 * transcripts of the window, and the pace changes slowly.
 */
const PROJECTION_REFRESH_MILLISECONDS = 5 * 60_000;
/** The plan windows of Claude, as the usage report names them. */
type PlanWindow = 'fiveHour' | 'sevenDay';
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
  /** Where each window is heading, the projection the usage popover shows. */
  private readonly projections = signal<Partial<Record<PlanWindow, PaceProjection>>>({});
  private projectionTimer: ReturnType<typeof setInterval> | undefined;

  readonly currentFiveHour = computed(() => activeWindow(this.fiveHour(), this.now()));
  readonly currentSevenDay = computed(() => activeWindow(this.sevenDay(), this.now()));

  constructor() {
    void this.load();
    onRuntimeEvent<AgentUsage>('usage:changed', (usage) => this.record(usage));
    setInterval(() => this.now.set(Date.now()), EXPIRY_CHECK_MILLISECONDS);
    this.followProjections(this.paceColors());
  }

  setPaceColors(enabled: boolean): void {
    this.paceColors.set(enabled);
    try {
      localStorage.setItem(PACE_COLORS_STORAGE_KEY, String(enabled));
    } catch {
      // Without storage, the choice lasts until the window closes.
    }
    this.followProjections(enabled);
  }

  /** The pace of a limit, when the meters show it. */
  paceOf(window: UsageWindow, name: PlanWindow): UsagePace | undefined {
    return this.paceColors()
      ? usagePace(window.usedPercentage, this.projections()[name])
      : undefined;
  }

  /** Reads the projections while the meters show the pace. */
  private followProjections(enabled: boolean): void {
    clearInterval(this.projectionTimer);
    this.projectionTimer = undefined;
    if (!enabled || !inDesktopHost()) {
      return;
    }
    void this.loadProjections();
    this.projectionTimer = setInterval(
      () => void this.loadProjections(),
      PROJECTION_REFRESH_MILLISECONDS,
    );
  }

  private async loadProjections(): Promise<void> {
    const windows: PlanWindow[] = ['fiveHour', 'sevenDay'];
    const reports = await Promise.allSettled(windows.map((name) => UsageService.Report(name)));
    const projections: Partial<Record<PlanWindow, PaceProjection>> = {};
    reports.forEach((report, index) => {
      // A window not reported yet, or without history, keeps the share used.
      if (report.status === 'fulfilled' && report.value.projection) {
        projections[windows[index]] = report.value.projection;
      }
    });
    this.projections.set(projections);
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
