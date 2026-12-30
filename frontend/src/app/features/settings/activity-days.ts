import type { Day } from '@backend/features/activity';
import { dayKey } from '@core/usage/time-range';

/** The number of weeks the grid shows, this one included: a whole year. */
export const WEEKS_SHOWN = 53;
const DAYS_IN_WEEK = 7;
/** The shades of an active day, from the quietest to the busiest. */
export const ACTIVITY_LEVELS = [1, 2, 3, 4] as const;

/** What the shade of a day stands for. */
export type ActivityMeasure = 'sessions' | 'commits' | 'lines' | 'pullRequests';

/** One square of the grid. */
export interface ActivityCell {
  date: Date;
  day: Day;
}

/** A month named above the week it starts in. */
export interface MonthMark {
  /** The column of the week, from zero. */
  week: number;
  start: Date;
}

/** How much of a measure a day holds. */
export function measured(day: Day, measure: ActivityMeasure): number {
  switch (measure) {
    case 'sessions':
      return day.sessions;
    case 'commits':
      return day.commits;
    case 'lines':
      return day.linesAdded + day.linesRemoved;
    case 'pullRequests':
      return day.pullRequestsOpened;
  }
}

/** Whether anything happened on a day. */
export function isActive(day: Day): boolean {
  return (
    day.sessions +
      day.commits +
      day.linesAdded +
      day.linesRemoved +
      day.pullRequestsOpened +
      day.pullRequestsMerged >
    0
  );
}

/**
 * Every day of the weeks shown, oldest first, from a Monday to today. A day
 * without activity has its square too, with nothing in it.
 */
export function cellsOf(days: readonly Day[], today: Date): ActivityCell[] {
  const daysSinceMonday = (today.getDay() + DAYS_IN_WEEK - 1) % DAYS_IN_WEEK;
  const count = (WEEKS_SHOWN - 1) * DAYS_IN_WEEK + daysSinceMonday + 1;
  const first = new Date(today.getFullYear(), today.getMonth(), today.getDate() - count + 1);
  return daysFrom(days, first, today);
}

/** Every day from one to today, oldest first, with or without activity. */
export function daysFrom(days: readonly Day[], first: Date, today: Date): ActivityCell[] {
  const known = new Map(days.map((day) => [day.day, day]));
  const cells: ActivityCell[] = [];
  let date = first;
  while (date <= today) {
    const key = dayKey(date);
    cells.push({ date, day: known.get(key) ?? emptyDay(key) });
    date = new Date(date.getFullYear(), date.getMonth(), date.getDate() + 1);
  }
  return cells;
}

/** The months that start in the weeks shown, at the week of their first day. */
export function monthMarks(cells: readonly ActivityCell[]): MonthMark[] {
  return cells.flatMap(({ date }, index) =>
    date.getDate() === 1 ? [{ week: Math.floor(index / DAYS_IN_WEEK), start: date }] : [],
  );
}

/**
 * The least a day needs for each shade above the first: the quarters of the
 * active days, so that one huge day does not turn all the others pale.
 */
export function levelThresholds(
  cells: readonly ActivityCell[],
  measure: ActivityMeasure,
): number[] {
  const values = cells
    .map((cell) => measured(cell.day, measure))
    .filter((value) => value > 0)
    .sort((first, second) => first - second);
  return ACTIVITY_LEVELS.slice(1).map(
    (_, index) =>
      values[Math.floor((values.length * (index + 1)) / ACTIVITY_LEVELS.length)] ?? Infinity,
  );
}

/** The shade of a value: zero for nothing, then one to four. */
export function levelOf(value: number, thresholds: readonly number[]): number {
  return value > 0 ? 1 + thresholds.filter((threshold) => value >= threshold).length : 0;
}

/** Adds up the days shown. */
export function totalOf(cells: readonly ActivityCell[]): Day {
  return cells.reduce(
    (sum, { day }) => ({
      day: '',
      sessions: sum.sessions + day.sessions,
      commits: sum.commits + day.commits,
      linesAdded: sum.linesAdded + day.linesAdded,
      linesRemoved: sum.linesRemoved + day.linesRemoved,
      pullRequestsOpened: sum.pullRequestsOpened + day.pullRequestsOpened,
      pullRequestsMerged: sum.pullRequestsMerged + day.pullRequestsMerged,
    }),
    emptyDay(''),
  );
}

/** The longest run of active days, and the one still going. */
export function streaksOf(cells: readonly ActivityCell[]): { current: number; longest: number } {
  let running = 0;
  let longest = 0;
  let beforeToday = 0;
  for (const { day } of cells) {
    beforeToday = running;
    running = isActive(day) ? running + 1 : 0;
    longest = Math.max(longest, running);
  }
  // Today is not over: without activity yet, it does not end the streak.
  return { current: running || beforeToday, longest };
}

function emptyDay(day: string): Day {
  return {
    day,
    sessions: 0,
    commits: 0,
    linesAdded: 0,
    linesRemoved: 0,
    pullRequestsOpened: 0,
    pullRequestsMerged: 0,
  };
}
