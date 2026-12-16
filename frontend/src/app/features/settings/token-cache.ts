import type { DayUsage } from '@backend/features/usage';

/** What the prompt cache held of the tokens sent over a range. */
export interface CacheEfficiency {
  /** Every token sent: new, written to the cache or read from it. */
  sent: number;
  read: number;
  /** The share of the tokens sent the cache held, from 0 to 1. */
  share: number;
}

/** How much the prompt cache held since a day (every day when empty). */
export function cacheEfficiencyOf(days: DayUsage[], since: string): CacheEfficiency {
  let sent = 0;
  let read = 0;
  for (const { day, tokens } of days) {
    if (day < since) {
      continue;
    }
    sent += tokens.input + tokens.cacheCreation + tokens.cacheRead;
    read += tokens.cacheRead;
  }
  return { sent, read, share: sent > 0 ? read / sent : 0 };
}
