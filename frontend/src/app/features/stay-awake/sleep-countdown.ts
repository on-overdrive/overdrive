const SECONDS_PER_MINUTE = 60;
const MILLISECONDS_PER_SECOND = 1000;

/** "1:05" left before the computer sleeps, never below "0:00". */
export function sleepCountdown(sleepsAt: number, now: number): string {
  const seconds = Math.max(0, Math.ceil((sleepsAt - now) / MILLISECONDS_PER_SECOND));
  const minutes = Math.floor(seconds / SECONDS_PER_MINUTE);
  return `${minutes}:${String(seconds % SECONDS_PER_MINUTE).padStart(2, '0')}`;
}
