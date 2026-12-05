/** Whether the limit holds at this pace: green, orange, red. */
export type UsagePace = 'safe' | 'tight' | 'over';

/** Where the usage of a window is heading, as the usage report projects it. */
export interface PaceProjection {
  /** When the limit would be reached, absent when not before the reset. */
  limitAt?: string | null;
  percentageAtReset: number;
}

/** A share expected at the reset from which the limit gets close. */
const TIGHT_PERCENTAGE = 85;
const LIMIT_PERCENTAGE = 100;

/**
 * Reads the pace from the projection the usage popover shows, so that the
 * meter and the popover agree: red when the limit would be reached before the
 * reset, orange when it would be close, green otherwise. Without a projection,
 * the share used so far decides.
 */
export function usagePace(usedPercentage: number, projection?: PaceProjection): UsagePace {
  if (usedPercentage >= LIMIT_PERCENTAGE || projection?.limitAt) {
    return 'over';
  }
  const expected = projection ? projection.percentageAtReset : usedPercentage;
  if (expected >= LIMIT_PERCENTAGE) {
    return 'over';
  }
  return expected >= TIGHT_PERCENTAGE ? 'tight' : 'safe';
}
