const HOUR = 60 * 60 * 1000;

/** The length of each limit of the Claude plan. */
export const FIVE_HOUR_WINDOW_MILLISECONDS = 5 * HOUR;
export const SEVEN_DAY_WINDOW_MILLISECONDS = 7 * 24 * HOUR;

/** Whether the limit holds at this pace: green, orange, red. */
export type UsagePace = 'safe' | 'tight' | 'over';

/** A projection from this share of the window used, as reached at reset. */
const TIGHT_PROJECTION = 85;
const OVER_PROJECTION = 100;
/**
 * The share of the window that must have passed before the pace is trusted:
 * a few minutes of work would otherwise project far past any limit.
 */
const MINIMUM_ELAPSED_SHARE = 0.1;

/**
 * Projects the usage at the reset from the pace so far: 30% used a third of
 * the way through ends near 90%. Red when the limit would be reached before
 * the reset, orange when it would be close, green otherwise.
 */
export function usagePace(
  usedPercentage: number,
  resetsAt: string | Date,
  windowMilliseconds: number,
  now = Date.now(),
): UsagePace {
  if (usedPercentage >= OVER_PROJECTION) {
    return 'over';
  }
  const remaining = Math.max(0, new Date(resetsAt).getTime() - now);
  const elapsedShare = Math.min(1, Math.max(0, 1 - remaining / windowMilliseconds));
  const projected = usedPercentage / Math.max(elapsedShare, MINIMUM_ELAPSED_SHARE);
  if (projected >= OVER_PROJECTION) {
    return 'over';
  }
  return projected >= TIGHT_PROJECTION ? 'tight' : 'safe';
}
