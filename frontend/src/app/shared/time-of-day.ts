/** A time of day in the given language, with the weekday when it is not today. */
export function timeOfDay(time: string | number | Date, locale = 'en'): string {
  const date = new Date(time);
  const sameDay = date.toDateString() === new Date().toDateString();
  return date.toLocaleString(locale, {
    weekday: sameDay ? undefined : 'short',
    hour: '2-digit',
    minute: '2-digit',
  });
}
