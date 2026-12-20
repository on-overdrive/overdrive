import { signal } from '@angular/core';
import type { UsageWindow } from '@backend/domain';
import type { WindowReport } from '@backend/features/usage';
import type { PaceProjection } from '@shared/usage-pace';

/** The plan windows of Claude, as the usage report names them. */
export type PlanWindow = 'fiveHour' | 'sevenDay';

const PLAN_WINDOWS: PlanWindow[] = ['fiveHour', 'sevenDay'];

/** What the projections need of a usage report. */
export type ProjectedReport = Pick<WindowReport, 'resetsAt' | 'projection'>;

/**
 * Where each plan window is heading, as last read. A reading that fails keeps
 * the one before, which only holds until its window resets.
 */
export class PaceProjections {
  private readonly reports = signal<Partial<Record<PlanWindow, ProjectedReport>>>({});

  constructor(private readonly read: (name: PlanWindow) => Promise<ProjectedReport>) {}

  /** Reads both windows again. */
  async refresh(): Promise<void> {
    await Promise.all(
      PLAN_WINDOWS.map(async (name) => {
        try {
          const report = await this.read(name);
          this.reports.update((reports) => ({ ...reports, [name]: report }));
        } catch {
          // Not reported yet, or out of reach: the next reading tells.
        }
      }),
    );
  }

  /** The projection of a window, unless it was read for one that reset since. */
  of(name: PlanWindow, window: UsageWindow): PaceProjection | undefined {
    const report = this.reports()[name];
    return report && timeOf(report.resetsAt) === timeOf(window.resetsAt)
      ? (report.projection ?? undefined)
      : undefined;
  }
}

function timeOf(date: string): number {
  return new Date(date).getTime();
}
