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

/** When the limit is reached, or the share expected at the reset, in English. */
export function alertSummary(
  alert: UsageAlertEvent,
  language: string,
): { text: string; values: Record<string, string> } {
  if (!alert.limitAt) {
    const share = `${Math.round(alert.projectedPercentage)}%`;
    return { text: '{share} expected at the reset', values: { share } };
  }
  const options: Intl.DateTimeFormatOptions =
    alert.window === 'sevenDay'
      ? { weekday: 'long', hour: '2-digit', minute: '2-digit' }
      : { hour: '2-digit', minute: '2-digit' };
  const time = new Intl.DateTimeFormat(language, options).format(new Date(alert.limitAt));
  return { text: 'Around {time}, at the current pace', values: { time } };
}

/** The conversations responsible, with their part of the recent usage. */
export function alertRows(alert: UsageAlertEvent): { label: string; value: string }[] {
  return (alert.consumers ?? []).map((consumer) => ({
    label: withProject(consumer.project, consumer.title),
    value: `${Math.round(consumer.share * 100)}%`,
  }));
}

/** Names a task after its project too: tasks of several projects share a title such as "main". */
export function withProject(project: string, title: string): string {
  return project && project !== title ? `${project} / ${title}` : title;
}

/** The task of the conversation that spends the most, when Overdrive runs it. */
export function alertTaskId(alert: UsageAlertEvent): string | undefined {
  return (alert.consumers ?? []).find((consumer) => consumer.taskId)?.taskId;
}
