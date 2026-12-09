import { RecurrenceKind, type Recurrence } from '@backend/features/schedules';

/** The days of a week from Monday, numbered as the backend does: Sunday is 0. */
export const WEEKDAYS = [1, 2, 3, 4, 5, 6, 0];

/** A Sunday, to name the weekdays from. */
const REFERENCE_SUNDAY = 4;

export function weekdayName(day: number, language: string): string {
  return new Intl.DateTimeFormat(language, { weekday: 'short' }).format(
    new Date(2026, 0, REFERENCE_SUNDAY + day),
  );
}

export function momentLabel(moment: string, language: string): string {
  return new Intl.DateTimeFormat(language, { dateStyle: 'medium', timeStyle: 'short' }).format(
    new Date(moment),
  );
}

/** How often a schedule runs, as a text to translate and its values. */
export function describeRecurrence(
  recurrence: Recurrence,
  language: string,
): { text: string; values: Record<string, string> } {
  switch (recurrence.kind) {
    case RecurrenceKind.RecurrenceKindHourly: {
      const every = recurrence.everyHours ?? 1;
      return every === 1
        ? { text: 'Every hour at :{minute}', values: { minute: recurrence.timeOfDay.slice(3) } }
        : {
            text: 'Every {count} hours from {time}',
            values: { count: String(every), time: recurrence.timeOfDay },
          };
    }
    case RecurrenceKind.RecurrenceKindDaily:
      return { text: 'Every day at {time}', values: { time: recurrence.timeOfDay } };
    case RecurrenceKind.RecurrenceKindWeekly: {
      const chosen = recurrence.weekdays ?? [];
      const days = WEEKDAYS.filter((day) => chosen.includes(day))
        .map((day) => weekdayName(day, language))
        .join(', ');
      return { text: 'Every {days} at {time}', values: { days, time: recurrence.timeOfDay } };
    }
    default:
      return {
        text: 'Once, on {date}',
        values: { date: recurrence.at ? momentLabel(recurrence.at, language) : '' },
      };
  }
}

/** The value of a datetime-local field, in local time; empty without a moment. */
export function localFieldValue(moment: string | null): string {
  if (!moment) {
    return '';
  }
  const date = new Date(moment);
  const local = new Date(date.getTime() - date.getTimezoneOffset() * 60_000);
  return local.toISOString().slice(0, 16);
}
