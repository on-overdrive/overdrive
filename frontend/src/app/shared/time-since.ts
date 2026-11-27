const MINUTE = 60_000;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;
const WEEK = 7 * DAY;

/** "now", "12m ago", "3h ago", "4d ago", then the date. */
export function timeSince(past: string | Date | number, now = Date.now()): string {
  const time = new Date(past).getTime();
  const elapsed = Math.max(0, now - time);
  if (elapsed < MINUTE) {
    return 'now';
  }
  if (elapsed < HOUR) {
    return `${Math.floor(elapsed / MINUTE)}m ago`;
  }
  if (elapsed < DAY) {
    return `${Math.floor(elapsed / HOUR)}h ago`;
  }
  if (elapsed < WEEK) {
    return `${Math.floor(elapsed / DAY)}d ago`;
  }
  return new Date(time).toLocaleDateString(undefined, { month: 'short', day: 'numeric' });
}
