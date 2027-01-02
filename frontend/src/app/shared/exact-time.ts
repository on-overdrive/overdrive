/** The date and the time of day, in the given language. */
export function exactTime(time: string | number | Date, locale = 'en'): string {
  return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' }).format(
    new Date(time),
  );
}
