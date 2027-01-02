/** The date and the time of day, in the given language; to the second with a medium time. */
export function exactTime(
  time: string | number | Date,
  locale = 'en',
  timeStyle: 'short' | 'medium' = 'short',
): string {
  return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle }).format(new Date(time));
}
