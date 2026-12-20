import { describe, expect, it } from 'vitest';
import type { UsageWindow } from '@backend/domain';
import { PaceProjections, type ProjectedReport } from './pace-projections';

const FIRST_RESET = '2026-12-20T15:00:00Z';
const NEXT_RESET = '2026-12-20T20:00:00Z';

const windowUntil = (resetsAt: string) => ({ usedPercentage: 40, resetsAt }) as UsageWindow;
const reportUntil = (resetsAt: string, percentageAtReset: number) =>
  ({ resetsAt, projection: { percentageAtReset } }) as ProjectedReport;

describe('PaceProjections', () => {
  it('gets the projection once the limits are reported, after a first failure', async () => {
    let report: ProjectedReport | undefined;
    const projections = new PaceProjections(async () => report ?? Promise.reject(new Error()));
    await projections.refresh();
    expect(projections.of('fiveHour', windowUntil(FIRST_RESET))).toBeUndefined();

    report = reportUntil(FIRST_RESET, 95);
    await projections.refresh();
    expect(projections.of('fiveHour', windowUntil(FIRST_RESET))?.percentageAtReset).toBe(95);
  });

  it('keeps the projection when a later reading fails, for its window alone', async () => {
    let failing = false;
    const projections = new PaceProjections(async (name) => {
      if (failing && name === 'fiveHour') {
        throw new Error();
      }
      return reportUntil(FIRST_RESET, failing ? 70 : 95);
    });
    await projections.refresh();
    failing = true;
    await projections.refresh();
    expect(projections.of('fiveHour', windowUntil(FIRST_RESET))?.percentageAtReset).toBe(95);
    expect(projections.of('sevenDay', windowUntil(FIRST_RESET))?.percentageAtReset).toBe(70);
  });

  it('drops the projection of a window that reset', async () => {
    const projections = new PaceProjections(async () => reportUntil(FIRST_RESET, 95));
    await projections.refresh();
    expect(projections.of('fiveHour', windowUntil(NEXT_RESET))).toBeUndefined();
  });
});
