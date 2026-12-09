import { RecurrenceKind } from '@backend/features/schedules';
import { describe, expect, it } from 'vitest';
import { describeRecurrence, localFieldValue } from './schedule-times';

describe('schedule times', () => {
  it('lists the days of a weekly schedule from Monday', () => {
    const description = describeRecurrence(
      {
        kind: RecurrenceKind.RecurrenceKindWeekly,
        at: null,
        timeOfDay: '09:00',
        weekdays: [0, 3, 1],
      },
      'en',
    );
    expect(description.values).toEqual({ days: 'Mon, Wed, Sun', time: '09:00' });
  });

  it('tells how often an hourly schedule runs', () => {
    const recurrence = {
      kind: RecurrenceKind.RecurrenceKindHourly,
      at: null,
      timeOfDay: '08:15',
      weekdays: null,
    };
    expect(describeRecurrence({ ...recurrence, everyHours: 1 }, 'en')).toEqual({
      text: 'Every hour at :{minute}',
      values: { minute: '15' },
    });
    expect(describeRecurrence({ ...recurrence, everyHours: 3 }, 'en').values).toEqual({
      count: '3',
      time: '08:15',
    });
  });

  it('gives a datetime field the local time it reads back', () => {
    const moment = new Date(2026, 11, 3, 22, 15).toISOString();
    expect(localFieldValue(moment)).toBe('2026-12-03T22:15');
    expect(localFieldValue(null)).toBe('');
  });
});
