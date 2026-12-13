import { describe, expect, it } from 'vitest';
import type { Day } from '@backend/features/activity';
import {
  cellsOf,
  daysFrom,
  levelOf,
  levelThresholds,
  monthMarks,
  streaksOf,
  totalOf,
} from './activity-days';

const day = (key: string, counts: Partial<Day> = {}): Day => ({
  day: key,
  sessions: 0,
  commits: 0,
  linesAdded: 0,
  linesRemoved: 0,
  pullRequestsOpened: 0,
  pullRequestsMerged: 0,
  ...counts,
});

/** A Wednesday. */
const today = new Date(2026, 11, 9, 15, 0);

describe('cellsOf', () => {
  it('goes from a Monday a year ago to today', () => {
    const cells = cellsOf([day('2026-12-08', { commits: 3 }), day('2020-01-01')], today);
    expect(cells).toHaveLength(52 * 7 + 3);
    expect(cells[0].date.getDay()).toBe(1);
    expect(cells.at(-1)?.day.day).toBe('2026-12-09');
    expect(cells.at(-2)?.day.commits).toBe(3);
  });

  it('ends with a whole week on a Sunday', () => {
    const cells = cellsOf([], new Date(2026, 11, 13));
    expect(cells).toHaveLength(53 * 7);
    expect(cells[0].date.getDay()).toBe(1);
  });
});

it('covers each day of a range, even over a change of time', () => {
  const cells = daysFrom([day('2026-10-25', { commits: 2 })], new Date(2026, 9, 20), today);
  expect(cells).toHaveLength(51);
  expect(new Set(cells.map((cell) => cell.day.day)).size).toBe(51);
  expect(totalOf(cells).commits).toBe(2);
});

it('names each month once, above the week of its first day', () => {
  const cells = cellsOf([], today);
  const marks = monthMarks(cells);
  expect(marks).toHaveLength(12);
  expect(marks.at(-1)?.start).toEqual(new Date(2026, 11, 1));
  expect(marks.at(-1)?.week).toBe(51);
});

describe('levels', () => {
  it('spreads the active days over the four shades despite a huge one', () => {
    const cells = cellsOf(
      [1, 2, 3, 50_000].map((linesAdded, index) => day(`2026-12-0${index + 1}`, { linesAdded })),
      today,
    );
    const thresholds = levelThresholds(cells, 'lines');
    expect([0, 1, 2, 3, 50_000].map((value) => levelOf(value, thresholds))).toEqual([
      0, 1, 2, 3, 4,
    ]);
  });

  it('gives no shade without activity', () => {
    const cells = cellsOf([], today);
    expect(levelOf(0, levelThresholds(cells, 'commits'))).toBe(0);
  });
});

describe('streaksOf', () => {
  const active = (...keys: string[]) =>
    cellsOf(
      keys.map((key) => day(key, { sessions: 1 })),
      today,
    );

  it('keeps the current streak while today has nothing yet', () => {
    expect(streaksOf(active('2026-12-07', '2026-12-08'))).toEqual({ current: 2, longest: 2 });
  });

  it('counts today, and ends after a whole day without activity', () => {
    expect(streaksOf(active('2026-12-08', '2026-12-09')).current).toBe(2);
    expect(streaksOf(active('2026-12-05', '2026-12-06', '2026-12-07'))).toEqual({
      current: 0,
      longest: 3,
    });
  });
});

it('adds up only the days shown', () => {
  const total = totalOf(
    cellsOf(
      [
        day('2024-05-25', { commits: 9 }),
        day('2026-12-01', { commits: 1, linesAdded: 5 }),
        day('2026-12-02', { commits: 2, linesRemoved: 4 }),
      ],
      today,
    ),
  );
  expect(total).toMatchObject({ commits: 3, linesAdded: 5, linesRemoved: 4 });
});
