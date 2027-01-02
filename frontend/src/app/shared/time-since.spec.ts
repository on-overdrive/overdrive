import { describe, expect, it } from 'vitest';
import { timeSince } from './time-since';

const MINUTE = 60_000;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;
const NOW = Date.UTC(2026, 5, 20, 12);

describe('timeSince', () => {
  it.each([
    ['en', 'now', '4m ago', '3h ago', '4d ago'],
    ['fr', 'maintenant', 'il y a 4 min', 'il y a 3 h', 'il y a 4 j'],
    ['es', 'ahora', 'hace 4 min', 'hace 3 h', 'hace 4 d'],
    ['zh', '现在', '4分钟前', '3小时前', '4天前'],
    ['ar', 'الآن', 'قبل 4 دقائق', 'قبل 3 ساعات', 'قبل 4 أيام'],
  ])('tells a time past in words, in %s', (language, ...expected) => {
    const told = [0, 4 * MINUTE, 3 * HOUR, 4 * DAY].map((elapsed) =>
      timeSince(NOW - elapsed, language, NOW).replace(/\u00a0|\u202f/g, ' '),
    );
    expect(told).toEqual(expected);
  });

  it('tells the date after a week', () => {
    expect(timeSince(NOW - 10 * DAY, 'en', NOW)).toBe('Jun 10');
  });
});
