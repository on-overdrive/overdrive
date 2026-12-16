import type { UsageAlertEvent } from '@backend/domain';

/** The title of each alert, by window and level, as the backend writes it. */
const TITLES: Record<string, string> = {
  'fiveHour/limit': 'The 5-hour limit will be reached',
  'fiveHour/threshold': 'The 5-hour limit fills up fast',
  'sevenDay/limit': 'The weekly limit will be reached',
  'sevenDay/threshold': 'The weekly limit fills up fast',
};

/** The title of an alert, in English; empty for an unknown one. */
export function alertTitle(alert: UsageAlertEvent): string {
  return TITLES[`${alert.window}/${alert.level}`] ?? '';
}

/**
 * When the limit is reached, or the share expected at the reset, then the
 * conversations responsible with their part:
 * "≈ 15:40 · Refactor the login 62% · Fix the tests 25%".
 */
export function alertDetails(alert: UsageAlertEvent, language: string): string {
  const parts: string[] = [];
  if (alert.limitAt) {
    const options: Intl.DateTimeFormatOptions =
      alert.window === 'sevenDay'
        ? { weekday: 'short', hour: '2-digit', minute: '2-digit' }
        : { hour: '2-digit', minute: '2-digit' };
    parts.push(`≈ ${new Intl.DateTimeFormat(language, options).format(new Date(alert.limitAt))}`);
  } else {
    parts.push(`→ ${Math.round(alert.projectedPercentage)}%`);
  }
  for (const consumer of alert.consumers ?? []) {
    parts.push(`${consumer.title} ${Math.round(consumer.share * 100)}%`);
  }
  return parts.join(' · ');
}

/** The task of the conversation that spends the most, when Overdrive runs it. */
export function alertTaskId(alert: UsageAlertEvent): string | undefined {
  return (alert.consumers ?? []).find((consumer) => consumer.taskId)?.taskId;
}
