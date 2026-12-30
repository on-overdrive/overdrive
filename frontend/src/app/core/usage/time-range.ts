import type { SegmentOption } from '@shared/segmented-control/segmented-control';

/** How far back the token usage page looks, today included. */
export type TimeRange = 'week' | 'month' | 'quarter' | 'year' | 'all';

export const TIME_RANGES: SegmentOption<TimeRange>[] = [
  { value: 'week', label: '7 days' },
  { value: 'month', label: '30 days' },
  { value: 'quarter', label: '90 days' },
  { value: 'year', label: '12 months' },
  { value: 'all', label: 'All time' },
];

const DEFAULT_RANGE: TimeRange = 'month';
const RANGE_STORAGE_KEY = 'overdrive.token-usage.range';

/** The days of the ranges counted in days; the others count whole months. */
const DAYS_OF_RANGE: Partial<Record<TimeRange, number>> = { week: 7, month: 30, quarter: 90 };
const MONTHS_IN_YEAR = 12;

/** The local date of a moment, as the backend writes the days. */
export function dayKey(date: Date): string {
  const month = String(date.getMonth() + 1).padStart(2, '0');
  const day = String(date.getDate()).padStart(2, '0');
  return `${date.getFullYear()}-${month}-${day}`;
}

/** The local midnight of a day written as 2006-01-02. */
export function dateOfDay(day: string): Date {
  const [year, month, date] = day.split('-').map(Number);
  return new Date(year, month - 1, date ?? 1);
}

/** Whether a range is long enough to be drawn month by month. */
export function isMonthly(range: TimeRange): boolean {
  return DAYS_OF_RANGE[range] === undefined;
}

/**
 * The first day a range covers, as 2006-01-02, or empty for every day. The
 * twelve months are whole, this one included.
 */
export function rangeStart(range: TimeRange, today: Date): string {
  if (range === 'all') {
    return '';
  }
  const days = DAYS_OF_RANGE[range];
  return dayKey(
    days === undefined
      ? new Date(today.getFullYear(), today.getMonth() - MONTHS_IN_YEAR + 1, 1)
      : new Date(today.getFullYear(), today.getMonth(), today.getDate() - days + 1),
  );
}

/** The range chosen last time. */
export function storedRange(): TimeRange {
  try {
    const stored = localStorage.getItem(RANGE_STORAGE_KEY);
    return TIME_RANGES.find((range) => range.value === stored)?.value ?? DEFAULT_RANGE;
  } catch {
    return DEFAULT_RANGE;
  }
}

export function storeRange(range: TimeRange): void {
  try {
    localStorage.setItem(RANGE_STORAGE_KEY, range);
  } catch {
    // The choice applies to this visit only.
  }
}
